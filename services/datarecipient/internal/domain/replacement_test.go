package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const newConsent = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

var replacedAt = time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)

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

// Verifies: DR-0920, DR-0830, DR-0831, DR-1025
func TestAConnectionIsReplacedOneTimeWithTheTimeOfTheNewConnection(t *testing.T) {
	events, err := domain.HandleConsent(authorised(t, consentExpiry), domain.ReplaceConsent{
		ReplacedBy: newConsent, At: replacedAt,
	})
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{
		domain.ConsentReplaced{ReplacedBy: newConsent, ReplacedAt: replacedAt},
	}, events)

	replaced := apply(authorised(t, consentExpiry), events)
	assert.True(t, replaced.Replaced)
	assert.False(t, replaced.Collectable(), "a replaced consent has no run")

	_, err = domain.HandleConsent(replaced, domain.ReplaceConsent{ReplacedBy: newConsent, At: replacedAt})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "a second replacement")

	_, err = domain.HandleConsent(replaced, domain.ExpireConsent{At: consentExpiry.Add(time.Hour)})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "no expiry after the replacement")

	expired := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: consentExpiry},
	})
	_, err = domain.HandleConsent(expired, domain.ReplaceConsent{ReplacedBy: newConsent, At: replacedAt})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "a consent that expired")

	_, err = domain.HandleConsent(given(t), domain.ReplaceConsent{ReplacedBy: newConsent, At: replacedAt})
	require.ErrorIs(t, err, domain.ErrConsentNotEnded, "a consent with no authorisation")
}

// Verifies: DR-0920
func TestTheDeletionOfTheDataIsRecordedAfterTheReplacement(t *testing.T) {
	replaced := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentReplaced{ReplacedBy: newConsent, ReplacedAt: replacedAt},
	})

	events, err := domain.HandleConsent(replaced, domain.RecordDataDeletion{})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentDataDeleted{}}, events)
}
