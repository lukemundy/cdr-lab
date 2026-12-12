package app

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrAccountNotFound means the account does not exist, or does not belong to a current connection of the member
// (services/datarecipient/design/accounts-and-transactions.md, DR-1114).
var ErrAccountNotFound = errors.New("the member has no account with the ID")

// CollectedAccount holds an account's stored data. AccountID is the data recipient's ID (DR-1115). The amounts are CDS
// AmountStrings, and nil when the bank returned no balance.
type CollectedAccount struct {
	AccountID        string
	ConsentID        string
	DisplayName      string
	ProductCategory  string
	CurrentBalance   *string
	AvailableBalance *string
	Currency         *string
}

type CollectedTransaction struct {
	EffectiveTime time.Time
	Description   string
	Amount        string
	Currency      string
	Pending       bool
}

// PageRequest holds a page number, starting at 1.
type PageRequest struct {
	Page int
	Size int
}

func (p PageRequest) Offset() int {
	return (p.Page - 1) * p.Size
}

type TransactionPage struct {
	Transactions []CollectedTransaction
	TotalRecords int
}

type AccountView struct {
	Account    CollectedAccount
	Connection Connection
}

// Account returns the account with its connection, or ErrAccountNotFound.
func (c Consents) Account(ctx context.Context, memberID int64, accountID string) (AccountView, error) {
	now := c.Now()

	account, found, err := c.Connections.Account(ctx, memberID, now, accountID)
	if err != nil {
		return AccountView{}, fmt.Errorf("read the account: %w", err)
	}

	if !found {
		return AccountView{}, ErrAccountNotFound
	}

	connections, err := c.Connections.Connections(ctx, memberID, now)
	if err != nil {
		return AccountView{}, fmt.Errorf("read the connections: %w", err)
	}

	for _, connection := range connections {
		if connection.ConsentID == account.ConsentID {
			return AccountView{Account: account, Connection: connection}, nil
		}
	}

	return AccountView{}, ErrAccountNotFound
}

// Transactions returns a page of the account's transactions, or ErrAccountNotFound.
func (c Consents) Transactions(
	ctx context.Context, memberID int64, accountID string, page PageRequest,
) (TransactionPage, error) {
	now := c.Now()

	_, found, err := c.Connections.Account(ctx, memberID, now, accountID)
	if err != nil {
		return TransactionPage{}, fmt.Errorf("read the account: %w", err)
	}

	if !found {
		return TransactionPage{}, ErrAccountNotFound
	}

	transactions, err := c.Connections.Transactions(ctx, memberID, now, accountID, page)
	if err != nil {
		return TransactionPage{}, fmt.Errorf("read the transactions: %w", err)
	}

	return transactions, nil
}
