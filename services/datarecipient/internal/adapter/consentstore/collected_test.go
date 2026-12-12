package consentstore_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var expiry = startedAt.Add(90 * 24 * time.Hour)

func connect(t testing.TB, events *eventstore.Store, consentID string) {
	t.Helper()

	give(t, events, consentID)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, consentID, domain.GrantAuthorisation{
		CDRArrangementID: "arr-" + consentID, ExpiresAt: expiry,
	}))
}

func run(started time.Time, data domain.CollectedData) domain.RecordCollection {
	return domain.RecordCollection{
		StartedAt: started, EndedAt: started.Add(time.Second), Trigger: domain.TriggerScheduled,
		Accounts: len(data.Accounts), Transactions: len(data.Transactions),
	}
}

func collect(
	t *testing.T, events *eventstore.Store, store consentstore.Store, started time.Time, data domain.CollectedData,
) error {
	t.Helper()

	return app.ConsentType.Execute(store.WithReplacement(t.Context(), first, data), events, first, run(started, data))
}

func transaction(account, id string, at time.Time) domain.Transaction {
	return domain.Transaction{
		BankAccountID: account, TransactionID: id, Status: "POSTED", Description: "Corner Coffee " + id,
		Amount: "-4.50", Currency: "AUD", PostingDateTime: at, ExecutionDateTime: at.Add(-time.Hour),
	}
}

type storedAccount struct {
	BankAccountID string
	DisplayName   string
	Current       *string
}

func storedAccounts(t *testing.T, pool *pgxpool.Pool) []storedAccount {
	t.Helper()

	rows, err := pool.Query(t.Context(), `
		SELECT bank_account_id, display_name, current_balance::text FROM collected_accounts ORDER BY bank_account_id`)
	require.NoError(t, err)

	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[storedAccount])
	require.NoError(t, err)

	return accounts
}

func storedTransactions(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()

	rows, err := pool.Query(t.Context(), `
		SELECT a.bank_account_id || '/' || t.transaction_id FROM collected_transactions t
		JOIN collected_accounts a USING (account_id) ORDER BY 1`)
	require.NoError(t, err)

	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)

	return ids
}

// Verifies: DR-0916, DR-1003, DR-1006
func TestTheGrantOfAConnectionInsertsItsFirstRunWithTheHeadersOfTheMember(t *testing.T) {
	_, events, store, runs := newStoresWithRuns(t)
	customer := cdrclient.CustomerPresent{
		IPAddress: "192.0.2.10", UserAgent: "Firefox/146.0", Accept: "application/json", AcceptLanguage: "en-AU",
	}
	require.NoError(t, store.RecordFlow(t.Context(), app.FlowRecord{
		ConsentID: first, MemberID: 42, Customer: customer, Scopes: []string{"openid"}, SharingDays: 90,
		StartedAt: startedAt,
	}))

	give(t, events, first)
	assert.Empty(t, runs.consentIDs, "a consent with no authorisation")

	connect(t, events, second)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
		CDRArrangementID: "arr-1", ExpiresAt: expiry,
	}))

	assert.Equal(t, []string{second, first}, runs.consentIDs)
	assert.Nil(t, runs.customers[0], "a connection with no record of its flow")
	assert.Equal(t, &customer, runs.customers[1])

	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{}))
	require.NoError(t, collect(t, events, store, startedAt.Add(time.Hour), domain.CollectedData{}))
	assert.Len(t, runs.consentIDs, 2, "a connection with a run has no new first run")
}

// Verifies: DR-1014, DR-1015, DR-1017, DR-1102
func TestASuccessfulRunStoresTheAccountsBalancesAndTransactionsWithItsEvent(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)

	posted := startedAt.Add(-24 * time.Hour)
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{
			{BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS"},
			{BankAccountID: "acc-2", DisplayName: "Card", ProductCategory: "CRED_AND_CHRG_CARDS"},
		},
		Balances: []domain.Balance{
			{BankAccountID: "acc-1", CurrentBalance: "1520.35", AvailableBalance: "1500.00", Currency: "AUD"},
		},
		Transactions: []domain.Transaction{transaction("acc-1", "t-1", posted), transaction("acc-2", "t-2", posted)},
	}))

	current := "1520.35"
	assert.Equal(t, []storedAccount{
		{BankAccountID: "acc-1", DisplayName: "Everyday", Current: &current},
		{BankAccountID: "acc-2", DisplayName: "Card"},
	}, storedAccounts(t, pool))
	assert.Equal(t, []string{"acc-1/t-1", "acc-2/t-2"}, storedTransactions(t, pool))

	var collectedAt time.Time
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT last_collected_at FROM consents").Scan(&collectedAt))
	assert.True(t, startedAt.Add(time.Second).Equal(collectedAt))

	var accountID, effective string
	require.NoError(t, pool.QueryRow(t.Context(), `
		SELECT account_id::text, effective_time::text FROM collected_transactions WHERE transaction_id = 't-1'`,
	).Scan(&accountID, &effective))
	assert.NotEqual(t, "acc-1", accountID, "the account has an ID of the data recipient")
}

// Verifies: DR-1017, DR-1018
func TestALaterRunReplacesTheAccountsAndOnlyTheTransactionsInItsWindow(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)

	old, recent := startedAt.Add(-30*24*time.Hour), startedAt.Add(-24*time.Hour)
	accounts := []domain.Account{
		{BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS"},
		{BankAccountID: "acc-2", DisplayName: "Card", ProductCategory: "CRED_AND_CHRG_CARDS"},
	}
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: accounts,
		Transactions: []domain.Transaction{
			transaction("acc-1", "old", old), transaction("acc-1", "pending", recent),
			transaction("acc-2", "card", recent),
		},
	}))

	later := startedAt.Add(24 * time.Hour)
	require.NoError(t, collect(t, events, store, later, domain.CollectedData{
		Accounts:     accounts[:1],
		Transactions: []domain.Transaction{transaction("acc-1", "posted", recent)},
		WindowStart:  startedAt.Add(-7 * 24 * time.Hour),
	}))

	assert.Equal(t, []string{"acc-1"}, []string{storedAccounts(t, pool)[0].BankAccountID})
	assert.Len(t, storedAccounts(t, pool), 1, "the account that the bank no longer gives is deleted")
	assert.Equal(t, []string{"acc-1/old", "acc-1/posted"}, storedTransactions(t, pool),
		"the run keeps the transaction before its window and replaces the pending transaction")
}

// Verifies: DR-1019, DR-1025
func TestARunThatTheConsentRefusesStoresNoData(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ExpireConsent{At: expiry}))

	err := collect(t, events, store, expiry, domain.CollectedData{
		Accounts: []domain.Account{{BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "X"}},
	})

	require.ErrorIs(t, err, domain.ErrNotCollectable)
	assert.Empty(t, storedAccounts(t, pool))
}

// Verifies: DR-0835
func TestTheDeletionOfAConnectionDeletesItsCollectedDataAndItsTokens(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, store.SaveTokens(t.Context(), first, app.ConnectionTokens{
		CDRArrangementID: "arr-1", AccessToken: "access", AccessTokenExpiresAt: startedAt, RefreshToken: "refresh",
		RefreshTokenExpiresAt: expiry,
	}))
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts:     []domain.Account{{BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "X"}},
		Transactions: []domain.Transaction{transaction("acc-1", "t-1", startedAt)},
	}))

	require.NoError(t, store.DeleteConnectionData(t.Context(), first))

	assert.Empty(t, storedAccounts(t, pool))
	assert.Empty(t, storedTransactions(t, pool))

	var tokens int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM connection_tokens").Scan(&tokens))
	assert.Zero(t, tokens)
}

// Verifies: DR-1009, DR-0017
func TestTheStoreReplacesTheAccessTokenAndTheRefreshTokenOfAConnection(t *testing.T) {
	_, _, store := newStores(t)
	require.NoError(t, store.SaveTokens(t.Context(), first, app.ConnectionTokens{
		CDRArrangementID: "arr-1", AccessToken: "access", AccessTokenExpiresAt: startedAt, RefreshToken: "refresh",
		RefreshTokenExpiresAt: expiry,
	}))

	refreshed := app.ConnectionTokens{
		CDRArrangementID: "arr-1", AccessToken: "new-access", AccessTokenExpiresAt: startedAt.Add(5 * time.Minute),
		RefreshToken: "new-refresh", RefreshTokenExpiresAt: expiry,
	}
	require.NoError(t, store.UpdateAccessToken(t.Context(), first, refreshed))

	tokens, err := store.Tokens(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, refreshed.AccessToken, tokens.AccessToken)
	assert.Equal(t, refreshed.RefreshToken, tokens.RefreshToken)
	assert.True(t, refreshed.AccessTokenExpiresAt.Equal(tokens.AccessTokenExpiresAt))

	require.Error(t, store.UpdateAccessToken(t.Context(), second, refreshed), "a consent with no tokens")
}

// Verifies: DR-1020
func TestTheReadModelRecordsWhenAConnectionNeedsAttention(t *testing.T) {
	pool, events, _ := newStores(t)
	connect(t, events, first)

	for _, reason := range []domain.CollectionFailure{domain.BankUnavailable, domain.ArrangementEnded} {
		require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordCollectionFailure{
			StartedAt: startedAt, EndedAt: startedAt, Trigger: domain.TriggerScheduled, Reason: reason,
		}))
	}

	rows, err := pool.Query(t.Context(), "SELECT needs_attention_at FROM consents")
	require.NoError(t, err)
	attention, err := pgx.CollectRows(rows, pgx.RowTo[*time.Time])
	require.NoError(t, err)

	require.Len(t, attention, 1)
	assert.NotNil(t, attention[0])
}

func consentStreamOf1000Events(tb testing.TB) *eventstore.Store {
	tb.Helper()

	_, events, _ := newStores(tb)
	connect(tb, events, first)

	runs := make([]domain.ConsentEvent, 0, 998)

	for i := range 998 {
		started := startedAt.Add(time.Duration(i) * time.Hour)
		runs = append(runs, domain.CollectionSucceeded{
			StartedAt: started, EndedAt: started.Add(3 * time.Second), Trigger: domain.TriggerScheduled,
			Accounts: 4, Transactions: 120,
		})
	}

	data, err := app.ConsentType.Encode(runs)
	require.NoError(tb, err)
	require.NoError(tb, events.Append(tb.Context(), eventsourcing.Append{
		StreamType: app.ConsentType.StreamType, StreamID: first, ExpectedVersion: 2, Events: data,
	}))

	return events
}

func TestAConsentStreamOf1000EventsLoadsEachRun(t *testing.T) {
	events := consentStreamOf1000Events(t)

	state, version, err := app.ConsentType.Load(t.Context(), events, first)

	require.NoError(t, err)
	assert.Equal(t, int64(1000), version)
	assert.Equal(t, 998, state.Collection.Runs)
}

// No limit: run it when the consent events change, to see the cost of loading without a snapshot.
func BenchmarkTheLoadOfAConsentStreamOf1000Events(b *testing.B) {
	events := consentStreamOf1000Events(b)

	for b.Loop() {
		_, _, err := app.ConsentType.Load(b.Context(), events, first)
		require.NoError(b, err)
	}
}

// Verifies: DR-1000, DR-1021, DR-1103, DR-1024
func TestTheReadModelGivesTheRunsOfEachConnection(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	connect(t, events, second)

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	require.Len(t, connections, 2)
	assert.True(t, connections[0].Collecting, "before the first run")

	scheduled := startedAt.Add(18 * time.Hour)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordCollectionFailure{
		StartedAt: scheduled, EndedAt: scheduled, Trigger: domain.TriggerScheduled, Reason: domain.BankUnavailable,
	}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, second, domain.RecordCollectionFailure{
		StartedAt: scheduled, EndedAt: scheduled, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}))

	current, err := store.CurrentConnections(t.Context(), startedAt)
	require.NoError(t, err)
	require.Len(t, current, 1, "a connection that needs attention has no scheduled run")
	assert.Equal(t, first, current[0].ConsentID)
	require.NotNil(t, current[0].LastScheduledAt)
	assert.True(t, scheduled.Equal(*current[0].LastScheduledAt))

	connections, err = store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)

	byID := map[string]app.Connection{}
	for _, c := range connections {
		byID[c.ConsentID] = c
	}

	assert.False(t, byID[first].Collecting)
	assert.True(t, byID[first].LastRunFailed)
	assert.False(t, byID[first].NeedsAttention)
	assert.True(t, byID[second].NeedsAttention)
}
