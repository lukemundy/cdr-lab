package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// collectedData has the accounts and the connections of the member 42 only, as the access check of the store gives.
type collectedData struct {
	connections []app.Connection
	records     []app.ConsentRecord
	accounts    map[string]app.CollectedAccount
	err         error
	pages       []app.PageRequest
	// reads has the time of each read of the collected data, for the access check of the store.
	reads []time.Time
}

var readTime = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func readAt() time.Time { return readTime }

func (c *collectedData) ConsentRecords(_ context.Context, memberID int64) ([]app.ConsentRecord, error) {
	if memberID != member {
		return nil, c.err
	}

	return c.records, c.err
}

func (c *collectedData) Connections(_ context.Context, memberID int64, at time.Time) ([]app.Connection, error) {
	c.reads = append(c.reads, at)

	if memberID != member {
		return nil, c.err
	}

	return c.connections, c.err
}

func (c *collectedData) Account(
	_ context.Context,
	memberID int64,
	at time.Time,
	accountID string,
) (app.CollectedAccount, bool, error) {
	c.reads = append(c.reads, at)
	account, found := c.accounts[accountID]

	return account, found && memberID == member, c.err
}

func (c *collectedData) Transactions(
	_ context.Context, _ int64, at time.Time, _ string, page app.PageRequest,
) (app.TransactionPage, error) {
	c.reads = append(c.reads, at)
	c.pages = append(c.pages, page)

	return app.TransactionPage{TotalRecords: 1}, c.err
}

func newCollectedData() *collectedData {
	account := app.CollectedAccount{AccountID: "a-1", ConsentID: "c-1", DisplayName: "Everyday"}

	return &collectedData{
		connections: []app.Connection{
			{ConsentID: "c-1", BankBrandID: "wattle", Accounts: []app.CollectedAccount{account}},
		},
		accounts: map[string]app.CollectedAccount{"a-1": account},
	}
}

// Verifies: DR-1107, DR-1114, DR-1249
func TestTheAccountOfTheMemberHasItsConnection(t *testing.T) {
	data := newCollectedData()
	consents := app.Consents{Connections: data, Now: readAt}

	view, err := consents.Account(t.Context(), member, "a-1")
	require.NoError(t, err)
	assert.Equal(t, "Everyday", view.Account.DisplayName)
	assert.Equal(t, "wattle", view.Connection.BankBrandID)
	assert.Equal(t, []time.Time{readTime, readTime}, data.reads, "each read has the time of the request (DR-1249)")

	_, err = consents.Account(t.Context(), 7, "a-1")
	require.ErrorIs(t, err, app.ErrAccountNotFound, "the account of a different member")

	data.connections = nil
	_, err = consents.Account(t.Context(), member, "a-1")
	require.ErrorIs(t, err, app.ErrAccountNotFound, "an account whose connection ended after the read")
}

// Verifies: DR-1114, DR-1116
func TestTheTransactionsOfAnAccountNeedAnAccountOfTheMember(t *testing.T) {
	data := newCollectedData()
	consents := app.Consents{Connections: data, Now: readAt}
	page := app.PageRequest{Page: 2, Size: 25}

	transactions, err := consents.Transactions(t.Context(), member, "a-1", page)
	require.NoError(t, err)
	assert.Equal(t, 1, transactions.TotalRecords)
	assert.Equal(t, []app.PageRequest{page}, data.pages)

	_, err = consents.Transactions(t.Context(), 7, "a-1", page)
	require.ErrorIs(t, err, app.ErrAccountNotFound)
	assert.Len(t, data.pages, 1, "no read of the transactions of a different member")
}

func TestAFailedReadOfTheCollectedDataIsNotANotFound(t *testing.T) {
	data := newCollectedData()
	data.err = errors.New("the database is down")
	consents := app.Consents{Connections: data, Now: readAt}

	_, err := consents.Account(t.Context(), member, "a-1")
	require.Error(t, err)
	require.NotErrorIs(t, err, app.ErrAccountNotFound)

	_, err = consents.Transactions(t.Context(), member, "a-1", app.PageRequest{Page: 1, Size: 25})
	require.Error(t, err)
	require.NotErrorIs(t, err, app.ErrAccountNotFound)
}
