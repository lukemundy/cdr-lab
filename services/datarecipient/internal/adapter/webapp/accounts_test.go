package webapp_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const accountID = "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"

// Verifies: DR-1107, DR-1108, DR-1115, DR-1117
func TestTheAccountHasItsBalancesAndTheConnectionWithTheNameOfItsBank(t *testing.T) {
	connected := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	current := "-12.00"
	account := app.CollectedAccount{
		AccountID: accountID, ConsentID: "c-1", DisplayName: "Card", ProductCategory: "CRED_AND_CHRG_CARDS",
		CurrentBalance: &current,
	}
	consents := &fakeConsents{account: app.AccountView{
		Account: account,
		Connection: app.Connection{
			ConsentID: "c-1", BankBrandID: "d7385786-wattle", AuthorisedAt: connected,
			ExpiresAt: connected.Add(30 * 24 * time.Hour), Collecting: true, Accounts: []app.CollectedAccount{account},
		},
	}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodGet, "/api/accounts/"+accountID, "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code, r.rec.Body.String())
	assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{
		"account": {"accountId": "`+accountID+`", "displayName": "Card", "productCategory": "CRED_AND_CHRG_CARDS",
			"currentBalance": "-12.00"},
		"connection": {"consentId": "c-1", "bankBrandId": "d7385786-wattle", "brandName": "Wattle Bank",
			"logoPath": "/bank-logos/d7385786-wattle", "connectedAt": "2026-11-29T08:00:00Z",
			"expiresAt": "2026-12-29T08:00:00Z", "collecting": true, "needsAttention": false,
			"endedByBank": false, "lastRunFailed": false, "transactionsShared": false, "accounts": [
				{"accountId": "`+accountID+`", "displayName": "Card", "productCategory": "CRED_AND_CHRG_CARDS",
					"currentBalance": "-12.00"}
			]}
	}`, r.rec.Body.String())
	assert.Equal(t, memberID, consents.memberID)
	assert.Equal(t, accountID, consents.accountID)
}

// Verifies: DR-1114
func TestAnAccountThatIsNotOfTheMemberIsNotFound(t *testing.T) {
	for _, path := range []string{"/api/accounts/" + accountID, "/api/accounts/" + accountID + "/transactions"} {
		t.Run(path, func(t *testing.T) {
			consents := &fakeConsents{err: app.ErrAccountNotFound}
			s, cookie := consentsSite(t, consents)

			r := s.do(t, http.MethodGet, path, "", cookie)

			assert.Equal(t, http.StatusNotFound, r.rec.Code)
		})
	}
}

// Verifies: DR-1110, DR-1111, DR-1116, DR-1117
func TestTheTransactionsAreAPageOf25ByDefault(t *testing.T) {
	consents := &fakeConsents{transactions: app.TransactionPage{
		TotalRecords: 26,
		Transactions: []app.CollectedTransaction{{
			EffectiveTime: time.Date(2026, 11, 28, 23, 30, 0, 0, time.UTC), Description: "Corner Bakery",
			Amount: "-12.00", Currency: "AUD", Pending: true,
		}},
	}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodGet, "/api/accounts/"+accountID+"/transactions", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code, r.rec.Body.String())
	assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{"totalRecords": 26, "totalPages": 2, "transactions": [
		{"effectiveTime": "2026-11-28T23:30:00Z", "description": "Corner Bakery", "amount": "-12.00",
			"currency": "AUD", "pending": true}
	]}`, r.rec.Body.String())
	assert.Equal(t, app.PageRequest{Page: 1, Size: 25}, consents.page)
	assert.Equal(t, accountID, consents.accountID)
}

// Verifies: DR-1116
func TestTheTransactionsHaveThePageAndThePageSizeOfTheRequest(t *testing.T) {
	for query, want := range map[string]app.PageRequest{
		"?page=3":              {Page: 3, Size: 25},
		"?page-size=100":       {Page: 1, Size: 100},
		"?page=2&page-size=10": {Page: 2, Size: 10},
	} {
		t.Run(query, func(t *testing.T) {
			consents := &fakeConsents{}
			s, cookie := consentsSite(t, consents)

			r := s.do(t, http.MethodGet, "/api/accounts/"+accountID+"/transactions"+query, "", cookie)

			require.Equal(t, http.StatusOK, r.rec.Code, r.rec.Body.String())
			assert.Equal(t, want, consents.page)
			assert.JSONEq(t, `{"totalRecords": 0, "totalPages": 0, "transactions": []}`, r.rec.Body.String())
		})
	}
}

// Verifies: DR-1116
func TestATransactionsPageThatIsNotValidGets400(t *testing.T) {
	for _, query := range []string{"?page=0", "?page=x", "?page-size=0", "?page-size=101", "?page=-1"} {
		t.Run(query, func(t *testing.T) {
			s, cookie := consentsSite(t, &fakeConsents{})

			r := s.do(t, http.MethodGet, "/api/accounts/"+accountID+"/transactions"+query, "", cookie)

			assert.Equal(t, http.StatusBadRequest, r.rec.Code)
		})
	}
}

func TestAFailureOfTheReadOfAnAccountIsAnUnexpectedError(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: errors.New("database is down")})

	r := s.do(t, http.MethodGet, "/api/accounts/"+accountID, "", cookie)

	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
	assert.NotContains(t, r.rec.Body.String(), "database")
}
