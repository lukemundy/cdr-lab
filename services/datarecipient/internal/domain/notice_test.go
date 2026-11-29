package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var receivedAt = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

func notice() domain.RecordNotice {
	return domain.RecordNotice{BankBrandID: bankBrandID, At: receivedAt}
}

// Verifies: DR-1243, DR-0831, DR-1025, DR-1244
func TestANoticeEndsTheCollectionConsentOneTimeWithTheBankAndTheTime(t *testing.T) {
	events, err := domain.HandleConsent(authorised(t, consentExpiry), notice())
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: receivedAt},
	}, events)

	ended := apply(authorised(t, consentExpiry), events)
	assert.True(t, ended.CollectionEnded)
	assert.Equal(t, receivedAt, ended.CollectionEndedAt)
	assert.False(t, ended.Collectable(receivedAt), "no run after a notice")
	assert.False(t, ended.Withdrawn, "the use consent stays current")
	assert.False(t, ended.Expired, "the use consent stays current")

	_, err = domain.HandleConsent(ended, notice())
	require.ErrorIs(t, err, domain.ErrArrangementNotCurrent, "a second notice")
}

// Verifies: DR-1231, DR-1249
func TestANoticeForAnArrangementThatTheBankCannotEndIsRefused(t *testing.T) {
	withdrawn := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: withdrawnAt},
	})
	expired := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: consentExpiry},
	})
	notAuthorised := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})

	for name, tc := range map[string]struct {
		state   domain.ConsentState
		command domain.RecordNotice
	}{
		"a different bank": {
			authorised(t, consentExpiry), domain.RecordNotice{BankBrandID: "other", At: receivedAt},
		},
		"no authorisation yet": {given(t), notice()},
		"no authorisation":     {notAuthorised, notice()},
		"withdrawn":            {withdrawn, notice()},
		"expired":              {expired, notice()},
		"past the expiry time, not recorded": {
			authorised(t, consentExpiry), domain.RecordNotice{BankBrandID: bankBrandID, At: consentExpiry},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.HandleConsent(tc.state, tc.command)

			assert.ErrorIs(t, err, domain.ErrArrangementNotCurrent)
		})
	}
}

// Verifies: DR-1259
func TestANoticeAlsoEndsAConnectionThatNeedsAttention(t *testing.T) {
	attention := apply(authorised(t, consentExpiry), []domain.ConsentEvent{domain.CollectionFailed{
		StartedAt: receivedAt.Add(-time.Hour), EndedAt: receivedAt.Add(-time.Hour), Trigger: domain.TriggerScheduled,
		Reason: domain.ArrangementEnded,
	}})

	events, err := domain.HandleConsent(attention, notice())

	require.NoError(t, err)
	assert.True(t, apply(attention, events).CollectionEnded)
}

// Verifies: DR-1197
func TestNoRunIsRecordedAfterANotice(t *testing.T) {
	ended := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: receivedAt},
	})

	_, err := domain.HandleConsent(ended, domain.RecordCollection{
		StartedAt: receivedAt.Add(-time.Second), EndedAt: receivedAt.Add(time.Second), Trigger: domain.TriggerScheduled,
	})

	assert.ErrorIs(t, err, domain.ErrNotCollectable)
}

// Verifies: DR-1244, DR-1247
func TestTheUseConsentEndsAfterANoticeByAWithdrawalOrAnExpiry(t *testing.T) {
	ended := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: receivedAt},
	})

	_, err := domain.HandleConsent(ended, onDashboard())
	require.NoError(t, err, "a withdrawal")

	_, err = domain.HandleConsent(ended, domain.ExpireConsent{At: consentExpiry})
	require.NoError(t, err, "an expiry")
}

func TestAConnectionThatTheBankEndedIsNotReplaceable(t *testing.T) {
	attention := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.CollectionFailed{EndedAt: receivedAt, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded},
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: receivedAt},
	})

	assert.False(t, attention.ReplaceableBy(attention.MemberID, bankBrandID))
}
