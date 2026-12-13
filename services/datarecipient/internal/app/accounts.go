package app

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrAccountNotFound also covers an account that does not belong to a current connection of the member.
var ErrAccountNotFound = errors.New("member has no account with this ID")

// CollectedAccount has the data recipient's AccountID, not the bank's. The amounts are CDS AmountStrings, and nil when
// the bank returned no balance.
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

// PageRequest numbers pages from 1.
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

func (c Consents) Account(ctx context.Context, memberID int64, accountID string) (AccountView, error) {
	now := c.Now()

	account, found, err := c.Connections.Account(ctx, memberID, now, accountID)
	if err != nil {
		return AccountView{}, fmt.Errorf("read account: %w", err)
	}

	if !found {
		return AccountView{}, ErrAccountNotFound
	}

	connections, err := c.Connections.Connections(ctx, memberID, now)
	if err != nil {
		return AccountView{}, fmt.Errorf("read connections: %w", err)
	}

	for _, connection := range connections {
		if connection.ConsentID == account.ConsentID {
			return AccountView{Account: account, Connection: connection}, nil
		}
	}

	return AccountView{}, ErrAccountNotFound
}

func (c Consents) Transactions(
	ctx context.Context, memberID int64, accountID string, page PageRequest,
) (TransactionPage, error) {
	now := c.Now()

	_, found, err := c.Connections.Account(ctx, memberID, now, accountID)
	if err != nil {
		return TransactionPage{}, fmt.Errorf("read account: %w", err)
	}

	if !found {
		return TransactionPage{}, ErrAccountNotFound
	}

	transactions, err := c.Connections.Transactions(ctx, memberID, now, accountID, page)
	if err != nil {
		return TransactionPage{}, fmt.Errorf("read transactions: %w", err)
	}

	return transactions, nil
}
