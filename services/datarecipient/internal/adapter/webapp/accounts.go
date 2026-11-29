package webapp

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// The page sizes of the transactions (services/datarecipient/design/accounts-and-transactions.md, DR-1116).
const (
	defaultPageSize = 25
	maxPageSize     = 100
)

const accountNotFound = "We cannot find this account. Go back to your banks."

type accountBody struct {
	AccountID        string  `json:"accountId"`
	DisplayName      string  `json:"displayName"`
	ProductCategory  string  `json:"productCategory"`
	CurrentBalance   *string `json:"currentBalance,omitempty"`
	AvailableBalance *string `json:"availableBalance,omitempty"`
	Currency         *string `json:"currency,omitempty"`
}

type accountDetailBody struct {
	Account    accountBody    `json:"account"`
	Connection connectionBody `json:"connection"`
}

type transactionBody struct {
	EffectiveTime time.Time `json:"effectiveTime"`
	Description   string    `json:"description"`
	Amount        string    `json:"amount"`
	Currency      string    `json:"currency"`
	Pending       bool      `json:"pending"`
}

type transactionsBody struct {
	Transactions []transactionBody `json:"transactions"`
	TotalRecords int               `json:"totalRecords"`
	TotalPages   int               `json:"totalPages"`
}

func offeredBanks(banks Banks) map[string]app.SelectableBank {
	offered := map[string]app.SelectableBank{}
	for _, b := range banks.Banks() {
		offered[b.BrandID] = b
	}

	return offered
}

func connectionOf(c app.Connection, offered map[string]app.SelectableBank) connectionBody {
	body := connectionBody{
		ConsentID: c.ConsentID, BankBrandID: c.BankBrandID, BrandName: unknownBankName, ConnectedAt: c.AuthorisedAt,
		ExpiresAt: c.ExpiresAt, LastCollectedAt: c.LastCollectedAt, LastRunAt: c.LastRunAt, Collecting: c.Collecting,
		NeedsAttention: c.NeedsAttention, EndedByBank: c.EndedByBank, LastRunFailed: c.LastRunFailed,
		TransactionsShared: c.TransactionsShared, Accounts: []accountBody{},
	}

	if bank, ok := offered[c.BankBrandID]; ok {
		body.BrandName = bank.Name
		if bank.HasLogo {
			body.LogoPath = logoPathPrefix + bank.BrandID
		}
	}

	for _, a := range c.Accounts {
		body.Accounts = append(body.Accounts, accountOf(a))
	}

	return body
}

func accountOf(a app.CollectedAccount) accountBody {
	return accountBody{
		AccountID: a.AccountID, DisplayName: a.DisplayName, ProductCategory: a.ProductCategory,
		CurrentBalance: a.CurrentBalance, AvailableBalance: a.AvailableBalance, Currency: a.Currency,
	}
}

func readAccount(consents Consents, banks Banks, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		view, err := consents.Account(r.Context(), memberID, r.PathValue("accountId"))

		switch {
		case err == nil:
			jsonhttp.Write(w, http.StatusOK, accountDetailBody{
				Account: accountOf(view.Account), Connection: connectionOf(view.Connection, offeredBanks(banks)),
			})
		case errors.Is(err, app.ErrAccountNotFound):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, accountNotFound)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get this account. Try again in a few minutes.")
		}
	}
}

func listTransactions(consents Consents, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		page, ok := pageOf(r)
		if !ok {
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusBadRequest, pageNotValid)

			return
		}

		transactions, err := consents.Transactions(r.Context(), memberID, r.PathValue("accountId"), page)

		switch {
		case err == nil:
			jsonhttp.Write(w, http.StatusOK, transactionsOf(transactions, page))
		case errors.Is(err, app.ErrAccountNotFound):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, accountNotFound)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get the transactions. Try again in a few minutes.")
		}
	}
}

func transactionsOf(page app.TransactionPage, request app.PageRequest) transactionsBody {
	body := transactionsBody{
		Transactions: []transactionBody{}, TotalRecords: page.TotalRecords,
		TotalPages: (page.TotalRecords + request.Size - 1) / request.Size,
	}

	for _, t := range page.Transactions {
		body.Transactions = append(body.Transactions, transactionBody(t))
	}

	return body
}

var pageNotValid = "The page must be a whole number of 1 or more, and the page size a whole number from 1 to " +
	strconv.Itoa(maxPageSize) + "."

func pageOf(r *http.Request) (app.PageRequest, bool) {
	page, pageOK := positive(r.URL.Query().Get("page"), 1)
	size, sizeOK := positive(r.URL.Query().Get("page-size"), defaultPageSize)

	return app.PageRequest{Page: page, Size: size}, pageOK && sizeOK && size <= maxPageSize
}

// positive gives the default for an empty value.
func positive(value string, byDefault int) (int, bool) {
	if value == "" {
		return byDefault, true
	}

	n, err := strconv.Atoi(value)

	return n, err == nil && n >= 1
}
