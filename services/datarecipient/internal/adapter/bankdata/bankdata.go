// Package bankdata gets the accounts, the balances and the transactions of a connection from the CDS resource APIs
// of a bank, through the CDR client library.
package bankdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	pageSize          = 1000
	accountsPath      = "/cds-au/v1/banking/accounts"
	balancesPath      = "/cds-au/v1/banking/accounts/balances"
	transactionsRoute = "/cds-au/v1/banking/accounts/{accountId}/transactions"
	defaultCurrency   = "AUD"
)

// amount is the CDS AmountString format.
var amount = regexp.MustCompile(`^-?[0-9]{1,16}(\.[0-9]{1,16})?$`)

var _ app.BankData = Client{}

type Client struct {
	CDR *cdrclient.Client
}

func (c Client) Accounts(ctx context.Context, call app.BankCall) ([]domain.Account, error) {
	var accounts []domain.Account

	err := c.CDR.GetPages(ctx, request(call, accountsPath, accountsPath, "3", nil), func(body []byte) error {
		var page struct {
			Data struct {
				Accounts []struct {
					AccountID       string `json:"accountId"`
					DisplayName     string `json:"displayName"`
					ProductCategory string `json:"productCategory"`
				} `json:"accounts"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return notValid("Get Accounts", "the body")
		}

		for _, a := range page.Data.Accounts {
			if a.AccountID == "" || a.DisplayName == "" || a.ProductCategory == "" {
				return notValid("Get Accounts", "an account")
			}

			accounts = append(accounts, domain.Account{
				BankAccountID: a.AccountID, DisplayName: a.DisplayName, ProductCategory: a.ProductCategory,
			})
		}

		return nil
	})

	return accounts, err
}

func (c Client) Balances(ctx context.Context, call app.BankCall) ([]domain.Balance, error) {
	var balances []domain.Balance

	err := c.CDR.GetPages(ctx, request(call, balancesPath, balancesPath, "2", nil), func(body []byte) error {
		var page struct {
			Data struct {
				Balances []struct {
					AccountID        string `json:"accountId"`
					CurrentBalance   string `json:"currentBalance"`
					AvailableBalance string `json:"availableBalance"`
					Currency         string `json:"currency"`
				} `json:"balances"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return notValid("Get Bulk Balances", "the body")
		}

		for _, b := range page.Data.Balances {
			if b.AccountID == "" || !amount.MatchString(b.CurrentBalance) || !amount.MatchString(b.AvailableBalance) {
				return notValid("Get Bulk Balances", "a balance")
			}

			balances = append(balances, domain.Balance{
				BankAccountID: b.AccountID, CurrentBalance: b.CurrentBalance, AvailableBalance: b.AvailableBalance,
				Currency: currency(b.Currency),
			})
		}

		return nil
	})

	return balances, err
}

func (c Client) Transactions(
	ctx context.Context, call app.BankCall, bankAccountID string, oldest time.Time,
) ([]domain.Transaction, error) {
	var query url.Values
	if !oldest.IsZero() {
		query = url.Values{"oldest-time": {oldest.UTC().Format(time.RFC3339)}}
	}

	path := accountsPath + "/" + url.PathEscape(bankAccountID) + "/transactions"

	var transactions []domain.Transaction

	err := c.CDR.GetPages(ctx, request(call, path, transactionsRoute, "2", query), func(body []byte) error {
		var page struct {
			Data struct {
				Transactions []transactionJSON `json:"transactions"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			return notValid("Get Transactions For Account", "the body")
		}

		for _, t := range page.Data.Transactions {
			transaction, ok := t.transaction(bankAccountID)
			if !ok {
				return notValid("Get Transactions For Account", "a transaction")
			}

			transactions = append(transactions, transaction)
		}

		return nil
	})

	return transactions, err
}

type transactionJSON struct {
	TransactionID     string `json:"transactionId"`
	Status            string `json:"status"`
	Description       string `json:"description"`
	Amount            string `json:"amount"`
	Currency          string `json:"currency"`
	PostingDateTime   string `json:"postingDateTime"`
	ExecutionDateTime string `json:"executionDateTime"`
}

// transaction refuses a transaction with no effective time, because the pages of the web app sort by it.
func (t transactionJSON) transaction(bankAccountID string) (domain.Transaction, bool) {
	posted, postedOK := optionalTime(t.PostingDateTime)
	executed, executedOK := optionalTime(t.ExecutionDateTime)

	if t.Status == "" || !amount.MatchString(t.Amount) || !postedOK || !executedOK ||
		(posted.IsZero() && executed.IsZero()) {
		return domain.Transaction{}, false
	}

	return domain.Transaction{
		BankAccountID: bankAccountID, TransactionID: t.TransactionID, Status: t.Status, Description: t.Description,
		Amount: t.Amount, Currency: currency(t.Currency), PostingDateTime: posted, ExecutionDateTime: executed,
	}, true
}

func optionalTime(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, true
	}

	t, err := time.Parse(time.RFC3339, value)

	return t, err == nil
}

func currency(value string) string {
	if value == "" {
		return defaultCurrency
	}

	return value
}

func request(call app.BankCall, path, route, version string, query url.Values) cdrclient.ResourceRequest {
	return cdrclient.ResourceRequest{
		BaseURI: call.ResourceBaseURI, Path: path, Route: route, Query: query, Version: version, PageSize: pageSize,
		AuthDate: call.AuthDate, Customer: call.Customer, AccessToken: call.AccessToken,
	}
}

// notValid names no value of the response, because the error text goes to the job row and to telemetry.
func notValid(endpoint, part string) error {
	return fmt.Errorf("%w: %s: %s", app.ErrResponseNotValid, endpoint, part)
}
