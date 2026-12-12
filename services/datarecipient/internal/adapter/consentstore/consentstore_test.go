package consentstore_test

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

const (
	first  = "0f7d3c1e-5b2a-4c8d-9e6f-1a2b3c4d5e6f"
	second = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"
)

var startedAt = time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)

// firstRuns records the first runs that the projection inserts, in the transaction of the append.
type firstRuns struct {
	consentIDs []string
	customers  []*cdrclient.CustomerPresent
}

func (f *firstRuns) InsertFirstRunTx(
	_ context.Context, _ pgx.Tx, consentID string, customer *cdrclient.CustomerPresent,
) error {
	f.consentIDs = append(f.consentIDs, consentID)
	f.customers = append(f.customers, customer)

	return nil
}

func newStores(t testing.TB) (*pgxpool.Pool, *eventstore.Store, consentstore.Store) {
	t.Helper()

	pool, events, store, _ := newStoresWithRuns(t)

	return pool, events, store
}

func newStoresWithRuns(t testing.TB) (*pgxpool.Pool, *eventstore.Store, consentstore.Store, *firstRuns) {
	t.Helper()

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	runs := &firstRuns{}

	return pool, eventstore.New(pool, consentstore.Projections(runs)...), consentstore.New(pool), runs
}

func sha(value string) []byte {
	sum := sha256.Sum256([]byte(value))

	return sum[:]
}

func give(t testing.TB, events *eventstore.Store, consentID string) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, consentID, domain.GiveConsent{
		ConsentID: consentID, MemberID: 42,
		Choices: domain.ConsentChoices{
			BankBrandID: "wattle", Scopes: []string{"bank:accounts.basic:read"}, SharingDays: 90, ConsentVersion: 1,
		},
	}))
}

// Verifies: DR-0918, DR-1101
func TestTheConnectionsOfAMemberAreTheAuthorisedConsentsTheNewestFirst(t *testing.T) {
	_, events, store := newStores(t)

	for _, id := range []string{first, second} {
		give(t, events, id)
		require.NoError(t, app.ConsentType.Execute(t.Context(), events, id, domain.GrantAuthorisation{
			CDRArrangementID: "arr-" + id, ExpiresAt: startedAt.Add(90 * 24 * time.Hour),
		}))
	}

	pending := "2b3c4d5e-6f7a-4b8c-9d0e-1f2a3b4c5d6e"
	give(t, events, pending)

	connections, err := store.Connections(t.Context(), 42, startedAt)

	require.NoError(t, err)
	require.Len(t, connections, 2)
	assert.Equal(t, []string{second, first}, []string{connections[0].ConsentID, connections[1].ConsentID})
	assert.Equal(t, "wattle", connections[0].BankBrandID)

	others, err := store.Connections(t.Context(), 7, startedAt)
	require.NoError(t, err)
	assert.Empty(t, others)
}

// Verifies: DR-0904, DR-0909, DR-0833
func TestAFlowIsOpenUntilItEndsAndThenHasNoSecrets(t *testing.T) {
	pool, _, store := newStores(t)

	require.NoError(t, store.RecordFlow(t.Context(), app.FlowRecord{
		ConsentID:   first,
		MemberID:    42,
		Customer:    cdrclient.CustomerPresent{IPAddress: "192.0.2.10"},
		Scopes:      []string{"openid"},
		SharingDays: 90,
		StartedAt:   startedAt,
	}))

	secrets := app.FlowSecrets{
		SessionHash: sha("session"), StateHash: sha("state"), Nonce: "nonce", CodeVerifier: "verifier",
		Issuer: "https://wattle-bank:8081", ClientID: "client",
	}
	require.NoError(t, store.SaveFlowSecrets(t.Context(), first, secrets))

	flow, found, err := store.OpenFlow(t.Context(), sha("state"))
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, secrets, flow.FlowSecrets)
	assert.Equal(t, "192.0.2.10", flow.Customer.IPAddress)
	assert.True(t, startedAt.Equal(flow.StartedAt))

	ended, err := store.EndFlow(t.Context(), first, startedAt.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, ended)

	ended, err = store.EndFlow(t.Context(), first, startedAt.Add(time.Minute))
	require.NoError(t, err)
	assert.False(t, ended, "a flow ends one time only")

	_, found, err = store.OpenFlow(t.Context(), sha("state"))
	require.NoError(t, err)
	assert.False(t, found)

	var secretCount int
	require.NoError(t, pool.QueryRow(t.Context(), `
		SELECT count(*) FROM authorisation_flows
		WHERE session_hash IS NOT NULL OR state_hash IS NOT NULL OR nonce IS NOT NULL OR code_verifier IS NOT NULL`,
	).Scan(&secretCount))
	assert.Zero(t, secretCount)

	var clientIP string
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT client_ip FROM authorisation_flows").Scan(&clientIP))
	assert.Equal(t, "192.0.2.10", clientIP, "the record stays")
}

// Verifies: DR-0913
func TestTheStoreKeepsTheTokensOfAConnection(t *testing.T) {
	pool, _, store := newStores(t)

	require.NoError(t, store.SaveTokens(t.Context(), first, app.ConnectionTokens{
		CDRArrangementID: "arr-1", AccessToken: "access", AccessTokenExpiresAt: startedAt.Add(5 * time.Minute),
		RefreshToken: "refresh", RefreshTokenExpiresAt: startedAt.Add(90 * 24 * time.Hour),
	}))

	var arrangementID, refresh string
	require.NoError(t, pool.QueryRow(t.Context(),
		"SELECT cdr_arrangement_id, refresh_token FROM connection_tokens WHERE consent_id = $1", first,
	).Scan(&arrangementID, &refresh))
	assert.Equal(t, "arr-1", arrangementID)
	assert.Equal(t, "refresh", refresh)
}

// Verifies: DR-0834, DR-0835
func TestAnExpiredConsentIsNoConnectionAndItsEndIsRecorded(t *testing.T) {
	pool, events, store := newStores(t)
	expires := startedAt.Add(90 * 24 * time.Hour)

	give(t, events, first)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
		CDRArrangementID: "arr-1", ExpiresAt: expires,
	}))
	require.NoError(t, store.SaveTokens(t.Context(), first, app.ConnectionTokens{
		CDRArrangementID: "arr-1", AccessToken: "access", AccessTokenExpiresAt: startedAt,
		RefreshToken: "refresh", RefreshTokenExpiresAt: expires,
	}))

	toEnd, err := store.ConsentsToEnd(t.Context(), expires.Add(-time.Second))
	require.NoError(t, err)
	assert.Empty(t, toEnd, "before the end of the sharing period")

	toEnd, err = store.ConsentsToEnd(t.Context(), expires)
	require.NoError(t, err)
	assert.Equal(t, []string{first}, toEnd)

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ExpireConsent{At: expires}))

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	assert.Empty(t, connections, "an expired consent is no connection")

	require.NoError(t, store.DeleteConnectionData(t.Context(), first))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordDataDeletion{}))

	toEnd, err = store.ConsentsToEnd(t.Context(), expires.Add(time.Hour))
	require.NoError(t, err)
	assert.Empty(t, toEnd, "an end with the deletion recorded")

	var tokens int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM connection_tokens").Scan(&tokens))
	assert.Zero(t, tokens)

	var expiredAt time.Time
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT expired_at FROM consents").Scan(&expiredAt))
	assert.True(t, expires.Equal(expiredAt))
}

// Verifies: DR-1249, DR-1105
func TestAConsentPastItsExpiryTimeIsNoConnectionAlsoBeforeTheRecordOfTheExpiry(t *testing.T) {
	_, events, store := newStores(t)
	connectWithTransactions(t, events)
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{Accounts: []domain.Account{everyday}}))
	accountID := accountIDOf(t, store)

	for name, at := range map[string]time.Time{
		"at the expiry time": expiry, "1 second after the expiry time": expiry.Add(time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			scheduled, err := store.CurrentConnections(t.Context(), at)
			require.NoError(t, err)
			assert.Empty(t, scheduled, "no scheduled run")

			connections, err := store.Connections(t.Context(), 42, at)
			require.NoError(t, err)
			assert.Empty(t, connections)

			_, found, err := store.Account(t.Context(), 42, at, accountID)
			require.NoError(t, err)
			assert.False(t, found)

			page, err := store.Transactions(t.Context(), 42, at, accountID, app.PageRequest{Page: 1, Size: 25})
			require.NoError(t, err)
			assert.Zero(t, page.TotalRecords)
		})
	}

	scheduled, err := store.CurrentConnections(t.Context(), expiry.Add(-time.Second))
	require.NoError(t, err)
	assert.Len(t, scheduled, 1, "1 second before the expiry time")
}

// Verifies: DR-0837
func TestTheOpenFlowsStartedBeforeATimeAreTheFlowsThatHaveNotEnded(t *testing.T) {
	_, _, store := newStores(t)

	for i, id := range []string{first, second} {
		require.NoError(t, store.RecordFlow(t.Context(), app.FlowRecord{
			ConsentID:   id,
			MemberID:    42,
			Customer:    cdrclient.CustomerPresent{IPAddress: "192.0.2.10"},
			Scopes:      []string{"openid"},
			SharingDays: 90,
			StartedAt:   startedAt.Add(time.Duration(i) * time.Hour),
		}))
	}

	ended, err := store.EndFlow(t.Context(), second, startedAt)
	require.NoError(t, err)
	require.True(t, ended)

	open, err := store.OpenFlowsStartedBefore(t.Context(), startedAt.Add(2*time.Hour))
	require.NoError(t, err)
	require.Len(t, open, 1)
	assert.Equal(t, first, open[0].ConsentID)
	assert.True(t, startedAt.Equal(open[0].StartedAt))

	open, err = store.OpenFlowsStartedBefore(t.Context(), startedAt)
	require.NoError(t, err)
	assert.Empty(t, open)
}
