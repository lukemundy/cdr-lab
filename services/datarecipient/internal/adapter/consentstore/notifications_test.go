package consentstore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-1261, DR-1262, DR-1263, DR-1287
func TestTheConsentsWithDueNotificationsAreTheConsentsWhoseStreamNeedsOne(t *testing.T) {
	_, events, store := newStores(t)
	give(t, events, second)
	connect(t, events, first)

	due, err := store.ConsentsWithDueNotifications(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{first}, due, "a consent with no authorisation needs no receipt")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first,
		domain.RecordNotification{Kind: domain.ReceiptOfConsent, At: startedAt}))
	due, err = store.ConsentsWithDueNotifications(t.Context())
	require.NoError(t, err)
	assert.Empty(t, due)

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first,
		domain.WithdrawConsent{Method: domain.WithdrawnOnDashboard, At: startedAt}))
	due, err = store.ConsentsWithDueNotifications(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{first}, due, "the withdrawal needs its receipt")
}

// Verifies: DR-1289
func TestASecondSenderDoesNotGetTheLockOfTheConsent(t *testing.T) {
	_, _, store := newStores(t)

	locked, err := store.WithConsentLock(t.Context(), first, func(ctx context.Context) error {
		again, err := store.WithConsentLock(ctx, first, func(context.Context) error {
			t.Error("the second sender runs")

			return nil
		})
		require.NoError(t, err)
		assert.False(t, again)

		other, err := store.WithConsentLock(ctx, second, func(context.Context) error { return nil })
		require.NoError(t, err)
		assert.True(t, other, "a different consent has a different lock")

		return nil
	})
	require.NoError(t, err)
	assert.True(t, locked)

	sendErr := errors.New("the mail server is not available")
	locked, err = store.WithConsentLock(t.Context(), first, func(context.Context) error { return sendErr })
	require.ErrorIs(t, err, sendErr)
	assert.True(t, locked, "the lock is free after the first sender")
}
