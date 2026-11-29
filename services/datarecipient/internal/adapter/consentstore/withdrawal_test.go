package consentstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// needsAttention makes the first consent a connection whose arrangement ended.
func needsAttention(t *testing.T, events *eventstore.Store) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordCollectionFailure{
		StartedAt: startedAt, EndedAt: startedAt, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}))
}

// giveReplacement gives the second consent, which replaces the first.
func giveReplacement(t *testing.T, events *eventstore.Store) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, second, domain.GiveConsent{
		ConsentID: second, MemberID: 42, Replaces: first,
		Choices: domain.ConsentChoices{
			BankBrandID: "wattle", Scopes: []string{domain.ScopeAccountsBasic}, SharingDays: 90, ConsentVersion: 1,
		},
	}))
}

// Verifies: DR-0920, DR-1105
func TestAConnectionThatAnAuthorisedConsentReplacesIsNoCurrentConnection(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday},
	}))
	accountID := accountIDOf(t, store)
	needsAttention(t, events)

	giveReplacement(t, events)

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	require.Len(t, connections, 1, "a consent with no authorisation replaces nothing")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, second, domain.GrantAuthorisation{
		CDRArrangementID: "arr-2", ExpiresAt: expiry,
	}))

	connections, err = store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	assert.Equal(t, []string{second}, []string{connections[0].ConsentID})
	assert.Len(t, connections, 1)

	_, found, err := store.Account(t.Context(), 42, startedAt, accountID)
	require.NoError(t, err)
	assert.False(t, found, "an account of the replaced connection")

	withdrawals, err := store.Withdrawals(t.Context())
	require.NoError(t, err)
	require.Len(t, withdrawals, 1)
	assert.Equal(t, first, withdrawals[0].ConsentID)
	assert.Equal(t, second, withdrawals[0].ReplacedBy)
	assert.WithinDuration(t, time.Now(), withdrawals[0].WithdrawnAt, time.Minute, "the time of the authorisation")

	replacedAt := withdrawals[0].WithdrawnAt
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.WithdrawConsent{
		Method: domain.WithdrawnByReplacement, ReplacedBy: second, At: replacedAt,
	}))

	toEnd, err := store.ConsentsToEnd(t.Context(), expiry.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, []string{second}, toEnd, "the end of the period does not end a replaced connection")

	withdrawals, err = store.Withdrawals(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []app.Withdrawal{{ConsentID: first, WithdrawnAt: replacedAt}}, withdrawals,
		"a recorded withdrawal with data that is not deleted")

	require.NoError(t, store.DeleteConnectionData(t.Context(), first))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordDataDeletion{}))

	withdrawals, err = store.Withdrawals(t.Context())
	require.NoError(t, err)
	assert.Empty(t, withdrawals)
}

// Verifies: DR-1105, DR-1025, DR-0922, DR-0831
func TestAWithdrawnConnectionIsNoCurrentConnectionUntilItsDataIsDeleted(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)

	withdrawnAt := startedAt.Add(time.Hour)

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.WithdrawConsent{
		Method: domain.WithdrawnOnDashboard, At: withdrawnAt,
	}))

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	assert.Empty(t, connections, "the home page does not show the connection")

	scheduled, err := store.CurrentConnections(t.Context(), startedAt)
	require.NoError(t, err)
	assert.Empty(t, scheduled, "no scheduled run")

	toEnd, err := store.ConsentsToEnd(t.Context(), expiry.Add(time.Hour))
	require.NoError(t, err)
	assert.Empty(t, toEnd, "the end of the period does not end a withdrawn consent")

	withdrawals, err := store.Withdrawals(t.Context())
	require.NoError(t, err)
	require.Len(t, withdrawals, 1)
	assert.Equal(t, first, withdrawals[0].ConsentID)
	assert.True(t, withdrawnAt.Equal(withdrawals[0].WithdrawnAt), "the time of the request")
	assert.Empty(t, withdrawals[0].ReplacedBy)

	var method string
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT withdrawal_method FROM consents").Scan(&method))
	assert.Equal(t, "dashboard", method)
}

// Verifies: DR-1201
func TestAWithdrawalBeforeTheAuthorisationHasNoArrangementToEnd(t *testing.T) {
	_, events, store := newStores(t)
	give(t, events, first)

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.WithdrawConsent{
		Method: domain.WithdrawnOnDashboard, At: startedAt,
	}))

	withdrawals, err := store.Withdrawals(t.Context())
	require.NoError(t, err)
	assert.Empty(t, withdrawals)
}
