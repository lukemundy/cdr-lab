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

	connections, err := store.Connections(t.Context(), 42)
	require.NoError(t, err)
	require.Len(t, connections, 1, "a consent with no authorisation replaces nothing")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, second, domain.GrantAuthorisation{
		CDRArrangementID: "arr-2", ExpiresAt: expiry,
	}))

	connections, err = store.Connections(t.Context(), 42)
	require.NoError(t, err)
	assert.Equal(t, []string{second}, []string{connections[0].ConsentID})
	assert.Len(t, connections, 1)

	_, found, err := store.Account(t.Context(), 42, accountID)
	require.NoError(t, err)
	assert.False(t, found, "an account of the replaced connection")

	replacements, err := store.Replacements(t.Context())
	require.NoError(t, err)
	require.Len(t, replacements, 1)
	assert.Equal(t, first, replacements[0].ConsentID)
	assert.Equal(t, second, replacements[0].ReplacedBy)
	assert.WithinDuration(t, time.Now(), replacements[0].ReplacedAt, time.Minute, "the time of the authorisation")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ReplaceConsent{
		ReplacedBy: second, At: replacements[0].ReplacedAt,
	}))

	toEnd, err := store.ConsentsToEnd(t.Context(), expiry.Add(time.Hour))
	require.NoError(t, err)
	assert.Equal(t, []string{second}, toEnd, "the end of the period does not end a replaced connection")

	replacements, err = store.Replacements(t.Context())
	require.NoError(t, err)
	assert.Len(t, replacements, 1, "a replacement with data that is not deleted")

	require.NoError(t, store.DeleteConnectionData(t.Context(), first))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordDataDeletion{}))

	replacements, err = store.Replacements(t.Context())
	require.NoError(t, err)
	assert.Empty(t, replacements)
}
