package consentstore_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// connectForAYear gives the time of the agreement, which the store takes from its own clock.
func connectForAYear(t *testing.T, events *eventstore.Store, consentID string) time.Time {
	t.Helper()

	give(t, events, consentID)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, consentID, domain.GrantAuthorisation{
		CDRArrangementID: "arr-" + consentID, ExpiresAt: time.Now().Add(365 * 24 * time.Hour),
	}))

	recorded, err := events.Read(t.Context(), app.ConsentType.StreamType, consentID)
	require.NoError(t, err)

	return recorded[0].RecordedAt
}

// Verifies: DR-1278, DR-1279
func TestTheMembersWithADueConsentAreThoseWithNoDashboardUseOrNotificationIn90Days(t *testing.T) {
	_, events, store := newStores(t)
	agreed := connectForAYear(t, events, first)
	day := func(n int) time.Time { return agreed.Add(time.Duration(n) * 24 * time.Hour) }
	members := func(at time.Time) []int64 {
		t.Helper()

		due, err := store.NinetyDayMembers(t.Context(), at)
		require.NoError(t, err)

		return due
	}

	assert.Empty(t, members(day(90).Add(-time.Second)))
	assert.Equal(t, []int64{42}, members(day(90)))

	require.NoError(t, store.RecordDashboardUse(t.Context(), 42, day(10)))
	require.NoError(t, store.RecordDashboardUse(t.Context(), 42, day(5)), "an older time does not replace it")
	assert.Empty(t, members(day(99)))
	assert.Equal(t, []int64{42}, members(day(100)))

	used, err := store.DashboardUsedAt(t.Context(), 42)
	require.NoError(t, err)
	assert.WithinDuration(t, day(10), used, time.Microsecond)

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first,
		domain.RecordNotification{Kind: domain.NinetyDayNotification, At: day(100)}))
	assert.Empty(t, members(day(189)), "the notification restarts the clock")
	assert.Equal(t, []int64{42}, members(day(190)))
	assert.Empty(t, members(day(366)), "a consent after its expiry time is not current")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first,
		domain.WithdrawConsent{Method: domain.WithdrawnOnDashboard, At: day(101)}))
	assert.Empty(t, members(day(190)))
}

// Verifies: DR-1281
func TestTheNinetyDayConsentsOfAMemberAreTheConsentsThatTheEventsDoNotEnd(t *testing.T) {
	_, events, store := newStores(t)
	connectForAYear(t, events, first)
	give(t, events, second)

	consents, err := store.NinetyDayConsents(t.Context(), 42)
	require.NoError(t, err)
	assert.Equal(t, []string{first}, consents, "a consent with no authorisation is not current")

	consents, err = store.NinetyDayConsents(t.Context(), 43)
	require.NoError(t, err)
	assert.Empty(t, consents)

	used, err := store.DashboardUsedAt(t.Context(), 42)
	require.NoError(t, err)
	assert.True(t, used.IsZero(), "no use of the dashboard")
}

// Verifies: DR-1289
func TestASecondSenderDoesNotGetTheLockOfTheMember(t *testing.T) {
	_, _, store := newStores(t)

	locked, err := store.WithMemberLock(t.Context(), 42, func(ctx context.Context) error {
		again, err := store.WithMemberLock(ctx, 42, func(context.Context) error {
			t.Error("the second sender runs")

			return nil
		})
		require.NoError(t, err)
		assert.False(t, again)

		other, err := store.WithMemberLock(ctx, 43, func(context.Context) error { return nil })
		require.NoError(t, err)
		assert.True(t, other, "a different member has a different lock")

		return nil
	})
	require.NoError(t, err)
	assert.True(t, locked)
}
