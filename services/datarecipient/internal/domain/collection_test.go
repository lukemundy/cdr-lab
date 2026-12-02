package domain_test

import (
	"fmt"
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

// Verifies: DR-1173
func TestTheStateHasTheEndOfTheFirstSuccessfulRunAndTheNumberOfSuccessfulRuns(t *testing.T) {
	second := runStart.Add(24 * time.Hour)
	failure := domain.CollectionFailed{
		StartedAt: second.Add(time.Hour), EndedAt: second.Add(time.Hour), Trigger: domain.TriggerScheduled,
		Reason: domain.BankUnavailable,
	}

	state := apply(authorised(t, consentExpiry), []domain.ConsentEvent{succeeded(runStart), succeeded(second), failure})

	assert.Equal(t, 3, state.Collection.Runs)
	assert.Equal(t, 2, state.Collection.Successes)
	assert.Equal(t, runStart.Add(2*time.Second), state.Collection.FirstSuccessEnded)
	assert.Equal(t, second.Add(2*time.Second), state.Collection.LastSuccessEnded)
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
	assert.True(t, state.Collectable(runStart), "a different reason waits for the next run")
}

// Verifies: DR-1020, DR-1021
func TestAnArrangementThatEndedMakesTheConnectionNeedAttentionWithNoMoreRuns(t *testing.T) {
	state := apply(authorised(t, consentExpiry), []domain.ConsentEvent{domain.CollectionFailed{
		StartedAt: runStart, EndedAt: runStart, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}})

	assert.True(t, state.Collection.NeedsAttention)
	assert.False(t, state.Collectable(runStart))

	_, err := domain.HandleConsent(state, domain.RecordCollection{StartedAt: runStart, Trigger: domain.TriggerMember})
	require.ErrorIs(t, err, domain.ErrNotCollectable)
}

// Verifies: DR-1025
func TestAConsentThatIsNotACurrentConnectionHasNoRun(t *testing.T) {
	expired := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: consentExpiry},
	})
	refused := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})
	withdrawn := apply(authorised(t, consentExpiry), []domain.ConsentEvent{
		domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: runStart},
	})

	for name, state := range map[string]domain.ConsentState{
		"pending": given(t), "not authorised": refused, "expired": expired, "withdrawn": withdrawn,
	} {
		assert.False(t, state.Collectable(runStart), name)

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

// Verifies: DR-1249, DR-1197
func TestAConsentHasNoRunFromItsExpiryTimeAlsoBeforeTheRecordOfTheExpiry(t *testing.T) {
	state := authorised(t, consentExpiry)

	assert.True(t, state.Collectable(consentExpiry.Add(-time.Second)))
	assert.False(t, state.Collectable(consentExpiry), "at the expiry time")
	assert.False(t, state.Collectable(consentExpiry.Add(time.Second)), "1 second after the expiry time")

	_, err := domain.HandleConsent(state, domain.RecordCollection{
		StartedAt: consentExpiry.Add(-time.Second), EndedAt: consentExpiry.Add(time.Second),
		Trigger: domain.TriggerScheduled,
	})
	require.ErrorIs(t, err, domain.ErrNotCollectable, "a run in progress at the expiry time stores no data")

	_, err = domain.HandleConsent(state, domain.RecordCollectionFailure{
		StartedAt: consentExpiry.Add(-time.Second), EndedAt: consentExpiry, Trigger: domain.TriggerScheduled,
		Reason: domain.BankUnavailable,
	})
	require.ErrorIs(t, err, domain.ErrNotCollectable, "a failure that ends at the expiry time")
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

var sydney = func() *time.Location {
	zone, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		panic(err)
	}

	return zone
}()

// consentAt finds a consent ID whose scheduled run is at the offset, so that a test can use a known time.
func consentAt(t *testing.T, offset time.Duration) string {
	t.Helper()

	for i := range 1_000_000 {
		id := fmt.Sprintf("consent-%d", i)
		if domain.ScheduledOffset(id) == offset {
			return id
		}
	}

	t.Fatalf("no consent ID has the offset %s", offset)

	return ""
}

// Verifies: DR-1000, DR-1001
func TestEachConnectionHasAFixedTimeInTheLowTrafficPeriod(t *testing.T) {
	seen := map[time.Duration]bool{}

	for i := range 200 {
		offset := domain.ScheduledOffset(fmt.Sprintf("0f7d3c1e-5b2a-4c8d-9e6f-%012d", i))

		assert.GreaterOrEqual(t, offset, time.Duration(0))
		assert.Less(t, offset, 6*time.Hour)

		seen[offset] = true
	}

	assert.Greater(t, len(seen), 190, "the times are random")

	first := domain.ScheduledOffset("c-1")
	assert.Equal(t, first, domain.ScheduledOffset("c-1"), "the time does not change")
}

// Verifies: DR-1000, DR-1001
func TestAScheduledRunIsDueFromItsTimeUntilTheEndOfTheLowTrafficPeriodOneTimeEachDay(t *testing.T) {
	id := consentAt(t, 2*time.Hour+17*time.Minute+5*time.Second)
	at := func(day, hour, minute, second int) time.Time {
		return time.Date(2026, 11, day, hour, minute, second, 0, sydney)
	}

	assert.False(t, domain.ScheduledRunDue(id, time.Time{}, at(30, 2, 17, 4)), "before its time")
	assert.True(t, domain.ScheduledRunDue(id, time.Time{}, at(30, 2, 17, 5)), "at its time")
	assert.True(t, domain.ScheduledRunDue(id, time.Time{}, at(30, 5, 59, 59)), "late in the period")
	assert.False(t, domain.ScheduledRunDue(id, time.Time{}, at(30, 6, 0, 0)), "after the period")
	assert.False(t, domain.ScheduledRunDue(id, at(30, 2, 18, 0), at(30, 3, 0, 0)), "a run that day")
	assert.True(t, domain.ScheduledRunDue(id, at(29, 2, 18, 0), at(30, 3, 0, 0)), "a run the day before")
	assert.False(t, domain.ScheduledRunDue(id, time.Time{}, at(30, 23, 0, 0)), "the day time")

	utc := time.Date(2026, 11, 29, 15, 17, 5, 0, time.UTC)
	assert.True(t, domain.ScheduledRunDue(id, time.Time{}, utc), "the time zone is Australia/Sydney")
}

// Verifies: DR-1000
func TestAScheduledRunInTheHourThatDaylightSavingTimeSkipsIsDueAfterTheChange(t *testing.T) {
	id := consentAt(t, 2*time.Hour+30*time.Minute)

	// Daylight saving time starts in Sydney at 02:00 on 4 October 2026, and the clock goes to 03:00.
	before := time.Date(2026, 10, 4, 1, 59, 0, 0, sydney)
	after := time.Date(2026, 10, 4, 3, 30, 0, 0, sydney)

	assert.False(t, domain.ScheduledRunDue(id, time.Time{}, before))
	assert.True(t, domain.ScheduledRunDue(id, time.Time{}, after))
}

// Verifies: DR-1005
func TestAMemberCanStartARun15SecondsAfterTheStartOfTheLastRunThatTheMemberWasPresentFor(t *testing.T) {
	state := authorised(t, consentExpiry)
	assert.True(t, state.MemberRunAvailableAt().IsZero())

	state = apply(state, []domain.ConsentEvent{succeeded(runStart)})
	assert.Equal(t, runStart.Add(15*time.Second), state.MemberRunAvailableAt())

	scheduled := runStart.Add(10 * time.Second)
	state = apply(state, []domain.ConsentEvent{domain.CollectionFailed{
		StartedAt: scheduled, EndedAt: scheduled, Trigger: domain.TriggerScheduled, Reason: domain.BankUnavailable,
	}})
	assert.Equal(t, runStart.Add(15*time.Second), state.MemberRunAvailableAt(), "a scheduled run is not counted")
	assert.Equal(t, scheduled, state.Collection.LastScheduledStarted)
	assert.True(t, state.Collection.LastRunFailed)
}
