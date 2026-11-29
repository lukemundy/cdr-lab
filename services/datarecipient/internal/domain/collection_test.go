package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var (
	consentExpiry = time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC)
	runStart      = time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
)

func succeeded(started time.Time) domain.CollectionSucceeded {
	return domain.CollectionSucceeded{
		StartedAt: started, EndedAt: started.Add(2 * time.Second), Trigger: domain.TriggerFirst, Accounts: 2,
		Transactions: 30,
	}
}

// Verifies: DR-1015
func TestASuccessfulRunRecordsItsTimesItsTriggerAndItsCounts(t *testing.T) {
	events, err := domain.HandleConsent(authorised(t, consentExpiry), domain.RecordCollection{
		StartedAt: runStart, EndedAt: runStart.Add(2 * time.Second), Trigger: domain.TriggerFirst, Accounts: 2,
		Transactions: 30,
	})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{succeeded(runStart)}, events)

	state := apply(authorised(t, consentExpiry), events)
	assert.Equal(t, 1, state.Collection.Runs)
	assert.Equal(t, runStart, state.Collection.LastSuccessStarted)
	assert.Equal(t, runStart.Add(2*time.Second), state.Collection.LastSuccessEnded)
}

// Verifies: DR-1016
func TestAFailedRunRecordsItsTimesItsTriggerAndItsReason(t *testing.T) {
	failure := domain.RecordCollectionFailure{
		StartedAt: runStart, EndedAt: runStart.Add(time.Second), Trigger: domain.TriggerScheduled,
		Reason: domain.BankUnavailable,
	}

	events, err := domain.HandleConsent(authorised(t, consentExpiry), failure)

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.CollectionFailed(failure)}, events)

	state := apply(authorised(t, consentExpiry), events)
	assert.Equal(t, 1, state.Collection.Runs)
	assert.True(t, state.Collectable(), "a different reason waits for the next run")
}

// Verifies: DR-1020, DR-1021
func TestAnArrangementThatEndedMakesTheConnectionNeedAttentionWithNoMoreRuns(t *testing.T) {
	state := apply(authorised(t, consentExpiry), []domain.ConsentEvent{domain.CollectionFailed{
		StartedAt: runStart, EndedAt: runStart, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}})

	assert.True(t, state.Collection.NeedsAttention)
	assert.False(t, state.Collectable())

	_, err := domain.HandleConsent(state, domain.RecordCollection{StartedAt: runStart, Trigger: domain.TriggerMember})
	require.ErrorIs(t, err, domain.ErrNotCollectable)
}

// Verifies: DR-1025
func TestAConsentThatIsNotACurrentConnectionHasNoRun(t *testing.T) {
	expired := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: consentExpiry},
	})
	refused := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})

	for name, state := range map[string]domain.ConsentState{
		"pending": given(t), "not authorised": refused, "expired": expired,
	} {
		assert.False(t, state.Collectable(), name)

		_, err := domain.HandleConsent(
			state,
			domain.RecordCollection{StartedAt: runStart, Trigger: domain.TriggerFirst},
		)
		require.ErrorIs(t, err, domain.ErrNotCollectable, name)

		_, err = domain.HandleConsent(state, domain.RecordCollectionFailure{
			StartedAt: runStart, Trigger: domain.TriggerFirst, Reason: domain.BankUnavailable,
		})
		require.ErrorIs(t, err, domain.ErrNotCollectable, name)
	}
}

// Verifies: DR-1011, DR-1012
func TestALaterRunStartsItsWindow7DaysBeforeTheStartOfTheLastSuccessfulRun(t *testing.T) {
	assert.True(t, authorised(t, consentExpiry).TransactionWindowStart().IsZero(), "the default window")

	failed := apply(authorised(t, consentExpiry), []domain.ConsentEvent{domain.CollectionFailed{
		StartedAt: runStart, EndedAt: runStart, Trigger: domain.TriggerFirst, Reason: domain.BankUnavailable,
	}})
	assert.True(t, failed.TransactionWindowStart().IsZero(), "no successful run before")

	later := runStart.Add(24 * time.Hour)
	state := apply(authorised(t, consentExpiry), []domain.ConsentEvent{succeeded(runStart), domain.CollectionFailed{
		StartedAt: later, EndedAt: later, Trigger: domain.TriggerScheduled, Reason: domain.BankUnavailable,
	}})
	assert.Equal(t, runStart.Add(-7*24*time.Hour), state.TransactionWindowStart())
}

// Verifies: DR-1109
func TestTheEffectiveTimeIsThePostingTimeOrTheExecutionTime(t *testing.T) {
	posted := time.Date(2026, 11, 20, 1, 0, 0, 0, time.UTC)
	executed := time.Date(2026, 11, 19, 23, 0, 0, 0, time.UTC)

	assert.Equal(t, posted, domain.Transaction{PostingDateTime: posted, ExecutionDateTime: executed}.EffectiveTime())
	assert.Equal(t, executed, domain.Transaction{ExecutionDateTime: executed}.EffectiveTime())
}
