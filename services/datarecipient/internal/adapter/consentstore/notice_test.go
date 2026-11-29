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

func receiveNotice(t *testing.T, events *eventstore.Store, consentID string) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, consentID, domain.RecordNotice{
		BankBrandID: "wattle", At: startedAt.Add(time.Hour),
	}))
}

// Verifies: DR-1230
func TestANoticeFindsTheConsentOfItsBankAndArrangementAlsoAfterTheTokensAreDeleted(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, store.SaveTokens(t.Context(), first, app.ConnectionTokens{
		CDRArrangementID: "arr-" + first, AccessToken: "access", AccessTokenExpiresAt: startedAt,
		RefreshToken: "refresh", RefreshTokenExpiresAt: expiry,
	}))
	require.NoError(t, store.DeleteConnectionData(t.Context(), first))

	consentID, found, err := store.ConsentOfArrangement(t.Context(), "wattle", "arr-"+first)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, first, consentID)

	_, found, err = store.ConsentOfArrangement(t.Context(), "redgum", "arr-"+first)
	require.NoError(t, err)
	assert.False(t, found, "a different bank")

	_, found, err = store.ConsentOfArrangement(t.Context(), "wattle", "arr-unknown")
	require.NoError(t, err)
	assert.False(t, found, "an unknown arrangement")
}

// Verifies: DR-1025, DR-1243, DR-1244
func TestAConnectionWithANoticeHasNoScheduledRunAndKeepsItsAccounts(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday},
	}))

	receiveNotice(t, events, first)

	scheduled, err := store.CurrentConnections(t.Context(), startedAt)
	require.NoError(t, err)
	assert.Empty(t, scheduled)

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	assert.Len(t, connections, 1, "the use consent stays current")
	assert.NotEmpty(t, accountIDOf(t, store), "the collected data stays")
}

// Verifies: DR-1246
func TestTheTokensOfAConnectionWithANoticeAreDeletedAndItsDataStays(t *testing.T) {
	pool, events, store := newStores(t)
	for _, consentID := range []string{first, second} {
		connect(t, events, consentID)
		require.NoError(t, store.SaveTokens(t.Context(), consentID, app.ConnectionTokens{
			CDRArrangementID: "arr-" + consentID, AccessToken: "access", AccessTokenExpiresAt: startedAt,
			RefreshToken: "refresh", RefreshTokenExpiresAt: expiry,
		}))
	}

	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday},
	}))
	receiveNotice(t, events, first)

	count, err := store.DeleteTokensOfEndedCollections(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	var consents []string
	require.NoError(t, pool.QueryRow(t.Context(),
		"SELECT array_agg(consent_id::text) FROM connection_tokens").Scan(&consents))
	assert.Equal(t, []string{second}, consents, "only the tokens of the consent with a notice")

	var accounts int
	require.NoError(t, pool.QueryRow(t.Context(),
		"SELECT count(*) FROM collected_accounts WHERE consent_id = $1", first).Scan(&accounts))
	assert.Equal(t, 1, accounts, "the collected data stays")

	count, err = store.DeleteTokensOfEndedCollections(t.Context())
	require.NoError(t, err)
	assert.Zero(t, count)
}

// Verifies: DR-1255, DR-1258
func TestTheRecordsOfAConnectionWithANoticeHaveTheTimeOfTheNoticeAlsoAfterItsEnd(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	receiveNotice(t, events, first)

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	require.Len(t, connections, 1)
	assert.True(t, connections[0].EndedByBank)
	assert.False(t, connections[0].Collecting, "no first run comes after a notice")

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.WithdrawConsent{
		Method: domain.WithdrawnOnDashboard, At: startedAt.Add(2 * time.Hour),
	}))

	records, err := store.ConsentRecords(t.Context(), 42)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotNil(t, records[0].CollectionEndedAt)
	assert.True(t, records[0].CollectionEndedAt.Equal(startedAt.Add(time.Hour)))
}
