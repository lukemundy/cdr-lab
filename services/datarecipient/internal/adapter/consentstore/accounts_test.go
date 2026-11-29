package consentstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var everyday = domain.Account{
	BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
}

// connectWithTransactions connects the first consent with the transaction cluster.
func connectWithTransactions(t *testing.T, events *eventstore.Store) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GiveConsent{
		ConsentID: first, MemberID: 42,
		Choices: domain.ConsentChoices{
			BankBrandID: "wattle", Scopes: []string{domain.ScopeAccountsBasic, domain.ScopeTransactions},
			SharingDays: 90, ConsentVersion: 1,
		},
	}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
		CDRArrangementID: "arr-1", ExpiresAt: expiry,
	}))
}

func accountIDOf(t *testing.T, store consentstore.Store) string {
	t.Helper()

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	require.Len(t, connections, 1)
	require.Len(t, connections[0].Accounts, 1)

	return connections[0].Accounts[0].AccountID
}

// Verifies: DR-1102, DR-1104, DR-1108
func TestTheConnectionsOfAMemberHaveTheCollectedAccountsAndBalances(t *testing.T) {
	_, events, store := newStores(t)
	connectWithTransactions(t, events)
	connect(t, events, second)

	card := domain.Account{BankAccountID: "acc-2", DisplayName: "Card", ProductCategory: "CRED_AND_CHRG_CARDS"}
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday, card},
		Balances: []domain.Balance{
			{BankAccountID: "acc-1", CurrentBalance: "1520.35", AvailableBalance: "1500.00", Currency: "AUD"},
		},
	}))

	connections, err := store.Connections(t.Context(), 42, startedAt)
	require.NoError(t, err)
	require.Len(t, connections, 2)

	newest, collected := connections[0], connections[1]
	assert.Equal(t, second, newest.ConsentID)
	assert.Empty(t, newest.Accounts)
	assert.Nil(t, newest.LastRunAt)
	assert.False(t, newest.TransactionsShared)

	assert.True(t, collected.TransactionsShared)
	assert.True(t, expiry.Equal(collected.ExpiresAt))
	require.NotNil(t, collected.LastRunAt)
	assert.True(t, startedAt.Add(time.Second).Equal(*collected.LastRunAt))

	require.Len(t, collected.Accounts, 2)

	current, available, currency := "1520.35", "1500.00", "AUD"
	assert.Equal(t, app.CollectedAccount{
		AccountID: collected.Accounts[1].AccountID, ConsentID: first, DisplayName: "Everyday",
		ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS", CurrentBalance: &current, AvailableBalance: &available,
		Currency: &currency,
	}, collected.Accounts[1], "the accounts are in the sequence of their names")
	assert.Equal(t, "Card", collected.Accounts[0].DisplayName)
	assert.Nil(t, collected.Accounts[0].CurrentBalance, "the bank gave no balance")
}

// Verifies: DR-1114, DR-1115
func TestAMemberGetsOnlyTheAccountsOfTheirCurrentConnections(t *testing.T) {
	_, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday},
	}))
	accountID := accountIDOf(t, store)

	account, found, err := store.Account(t.Context(), 42, startedAt, accountID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "Everyday", account.DisplayName)
	assert.Equal(t, first, account.ConsentID)

	for name, tc := range map[string]struct {
		memberID  int64
		accountID string
	}{
		"a different member":   {memberID: 7, accountID: accountID},
		"no account":           {memberID: 42, accountID: "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"},
		"an ID that is no ID":  {memberID: 42, accountID: "acc-1"},
		"the ID from the bank": {memberID: 42, accountID: everyday.BankAccountID},
	} {
		t.Run(name, func(t *testing.T) {
			_, found, err := store.Account(t.Context(), tc.memberID, startedAt, tc.accountID)
			require.NoError(t, err)
			assert.False(t, found)
		})
	}

	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ExpireConsent{At: expiry}))

	_, found, err = store.Account(t.Context(), 42, startedAt, accountID)
	require.NoError(t, err)
	assert.False(t, found, "an account of a consent that expired")
}

// Verifies: DR-1109, DR-1110, DR-1111, DR-1116
func TestTheTransactionsOfAnAccountAreInPagesInTheSequenceOfTheirEffectiveTime(t *testing.T) {
	_, events, store := newStores(t)
	connectWithTransactions(t, events)

	var transactions []domain.Transaction

	for i := range 29 {
		transactions = append(transactions, transaction("acc-1", "t-"+string(rune('a'+i)),
			startedAt.Add(-time.Duration(i+2)*time.Hour)))
	}

	pending := domain.Transaction{
		BankAccountID: "acc-1", TransactionID: "pending", Status: "PENDING", Description: "Corner Bakery",
		Amount: "-12.00", Currency: "AUD", ExecutionDateTime: startedAt.Add(-time.Hour),
	}
	transactions = append(transactions, pending)

	require.NoError(t, collect(t, events, store, startedAt, domain.CollectedData{
		Accounts: []domain.Account{everyday}, Transactions: transactions,
	}))
	accountID := accountIDOf(t, store)

	page, err := store.Transactions(t.Context(), 42, startedAt, accountID, app.PageRequest{Page: 1, Size: 25})
	require.NoError(t, err)
	assert.Equal(t, 30, page.TotalRecords)
	require.Len(t, page.Transactions, 25)
	assert.Equal(t, app.CollectedTransaction{
		EffectiveTime: startedAt.Add(-time.Hour), Description: "Corner Bakery", Amount: "-12.00", Currency: "AUD",
		Pending: true,
	}, normalised(page.Transactions[0]), "the execution time is the effective time of a pending transaction")
	assert.Equal(t, "Corner Coffee t-a", page.Transactions[1].Description)
	assert.False(t, page.Transactions[1].Pending)

	last, err := store.Transactions(t.Context(), 42, startedAt, accountID, app.PageRequest{Page: 2, Size: 25})
	require.NoError(t, err)
	require.Len(t, last.Transactions, 5)
	assert.Equal(t, "Corner Coffee t-"+string(rune('a'+28)), last.Transactions[4].Description)

	after, err := store.Transactions(t.Context(), 42, startedAt, accountID, app.PageRequest{Page: 3, Size: 25})
	require.NoError(t, err)
	assert.Empty(t, after.Transactions)
	assert.Equal(t, 30, after.TotalRecords)

	other, err := store.Transactions(t.Context(), 7, startedAt, accountID, app.PageRequest{Page: 1, Size: 25})
	require.NoError(t, err)
	assert.Empty(t, other.Transactions, "the transactions of a different member")
	assert.Zero(t, other.TotalRecords)
}

// normalised gives the effective time in UTC, so that a comparison does not depend on the time zone of the database.
func normalised(t app.CollectedTransaction) app.CollectedTransaction {
	t.EffectiveTime = t.EffectiveTime.UTC()

	return t
}
