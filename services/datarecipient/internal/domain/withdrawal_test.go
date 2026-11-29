package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const newConsent = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

var withdrawnAt = time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

func onDashboard() domain.WithdrawConsent {
	return domain.WithdrawConsent{Method: domain.WithdrawnOnDashboard, At: withdrawnAt}
}

// Verifies: DR-0921, DR-0831
func TestAConsentRecordsTheConsentThatItReplaces(t *testing.T) {
	events, err := domain.HandleConsent(domain.ConsentState{}, domain.GiveConsent{
		ConsentID: newConsent, MemberID: 42, Replaces: "c-1",
	})
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{
		domain.ConsentGiven{ConsentID: newConsent, MemberID: 42, ReplacesConsentID: "c-1"},
	}, events)
	assert.Equal(t, "c-1", apply(domain.ConsentState{}, events).Replaces)
}

// Verifies: DR-1196, DR-0830, DR-0831, DR-1025
func TestAWithdrawalEndsTheConsentOneTimeWithItsMethodAndTime(t *testing.T) {
	events, err := domain.HandleConsent(authorised(t, consentExpiry), onDashboard())
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{
		domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: withdrawnAt},
	}, events)

	withdrawn := apply(authorised(t, consentExpiry), events)
	assert.True(t, withdrawn.Withdrawn)
	assert.Equal(t, withdrawnAt, withdrawn.WithdrawnAt)
	assert.False(t, withdrawn.Collectable(withdrawnAt), "a withdrawn consent has no run")

	_, err = domain.HandleConsent(withdrawn, onDashboard())
	require.ErrorIs(t, err, domain.ErrConsentEnded, "a second withdrawal")

	_, err = domain.HandleConsent(withdrawn, domain.ExpireConsent{At: consentExpiry.Add(time.Hour)})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "no expiry after the withdrawal")

	expired := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: consentExpiry},
	})
	_, err = domain.HandleConsent(expired, onDashboard())
	require.ErrorIs(t, err, domain.ErrConsentEnded, "a consent that expired")

	refused := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})
	_, err = domain.HandleConsent(refused, onDashboard())
	require.ErrorIs(t, err, domain.ErrConsentEnded, "a flow with no authorisation")
}

// Verifies: DR-1196, DR-0920, DR-0831
func TestAReplacementIsAWithdrawalThatRecordsTheNewConnection(t *testing.T) {
	events, err := domain.HandleConsent(authorised(t, consentExpiry), domain.WithdrawConsent{
		Method: domain.WithdrawnByReplacement, ReplacedBy: newConsent, At: withdrawnAt,
	})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentWithdrawn{
		Method: domain.WithdrawnByReplacement, ReplacedBy: newConsent, WithdrawnAt: withdrawnAt,
	}}, events)
}

// Verifies: DR-1201
func TestAWithdrawalBeforeTheAuthorisationEndsTheFlow(t *testing.T) {
	events, err := domain.HandleConsent(given(t), onDashboard())
	require.NoError(t, err)

	withdrawn := apply(given(t), events)

	_, err = domain.HandleConsent(withdrawn, domain.GrantAuthorisation{CDRArrangementID: "arr-1"})
	require.ErrorIs(t, err, domain.ErrFlowEnded)

	_, err = domain.HandleConsent(withdrawn, domain.RefuseAuthorisation{ErrorCode: domain.FlowExpired})
	require.ErrorIs(t, err, domain.ErrFlowEnded)
}

// Verifies: DR-1199
func TestTheDeletionOfTheDataIsRecordedAfterTheWithdrawal(t *testing.T) {
	withdrawn := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: withdrawnAt},
	})

	events, err := domain.HandleConsent(withdrawn, domain.RecordDataDeletion{})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentDataDeleted{}}, events)
}
