//go:build conformance

package datarecipient

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// All member, customer, account and transaction data in this file is invented.

const (
	password = "a quiet orange kayak on the river"
	// consentVersion is the version of the text of the consent page that the member read, as the web UI sends it.
	consentVersion = 2
)

var verificationToken = regexp.MustCompile(`/verify-email#token=([\w-]+)`)

// newAddress gives an email address that no other test uses.
func newAddress(domain string) string {
	return strings.ToLower(rand.Text()) + "@" + domain
}

// newAccountNumber gives an account number of 8 digits that starts with 7. The other packages use account numbers
// that do not start with 7.
func newAccountNumber(t *testing.T) string {
	t.Helper()

	n, err := rand.Int(rand.Reader, big.NewInt(10_000_000))
	require.NoError(t, err)

	return fmt.Sprintf("7%07d", n.Int64())
}

type bankCustomer struct {
	customer    labtest.BankCustomer
	account     labtest.BankAccount
	description string
}

// newBankCustomer creates a customer of the default bank with one open account and one transaction.
func newBankCustomer(t *testing.T) bankCustomer {
	t.Helper()

	customer := labtest.CreateBankCustomer(t, labtest.BankCustomerRequest{
		FirstName: "Alex", LastName: "Example", EmailAddress: newAddress("mail.test"),
	})
	account := labtest.CreateBankAccount(t, customer.CustomerNumber, labtest.BankAccount{
		DisplayName:     "Everyday " + rand.Text()[:8],
		ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
		ProductName:     "Everyday Account",
		BSB:             "372100",
		AccountNumber:   newAccountNumber(t),
	})
	description := "Corner Cafe " + rand.Text()[:8]
	// Some hours ago, so that the transaction is in the default period of the bank also with a small clock skew.
	labtest.CreateBankTransaction(t, customer.CustomerNumber, account.AccountID, labtest.BankTransaction{
		Type: "PAYMENT", Status: "POSTED", Description: description, Amount: "-4.50", Reference: "Card",
		PostingDateTime: time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339),
	})

	return bankCustomer{customer: customer, account: account, description: description}
}

// signUp makes a member with member details and starts a session.
func signUp(t *testing.T, app webApp) {
	t.Helper()

	address := newAddress("example.test")
	app.callFor(http.MethodPost, "/api/sign-ups", map[string]any{"email": address}, http.StatusAccepted, nil)

	emails := labtest.WaitForEmails(t, address, 1)
	token := verificationToken.FindStringSubmatch(emails[0].Text)
	require.Len(t, token, 2, "the email has a verification link: %s", emails[0].Text)

	app.callFor(http.MethodPost, "/api/sign-ups/verification",
		map[string]any{"token": token[1], "password": password}, http.StatusNoContent, nil)
	app.callFor(http.MethodPost, "/api/session",
		map[string]any{"email": address, "password": password}, http.StatusNoContent, nil)
	app.callFor(http.MethodPut, "/api/member-details", map[string]any{
		"givenNames": "Alex", "familyName": "Citizen", "oneName": false, "dateOfBirth": "1990-03-15",
		"mobileNumber": "0412 345 678", "unit": "", "streetNumber": "12", "streetName": "Example Street",
		"suburb": "Sampletown", "state": "NSW", "postcode": "2000",
	}, http.StatusNoContent, nil)
}

// bankURL gives the same request at the issuer, because the suite cannot reach the browser base URI of the bank.
func bankURL(t *testing.T, authorisationURL string) string {
	t.Helper()

	issuer := labtest.Env(t, "DATAHOLDER_ISSUER")
	endpoint, ok := labtest.OpenIDConfiguration(t, issuer)["authorization_endpoint"].(string)
	require.True(t, ok, "the bank has an authorization_endpoint")
	require.True(t, strings.HasPrefix(endpoint, labtest.Env(t, "DATAHOLDER_BROWSER_BASE_URL")+"/"), endpoint)

	target, err := url.Parse(authorisationURL)
	require.NoError(t, err)
	assert.Equal(t, endpoint, target.Scheme+"://"+target.Host+target.Path)
	assert.ElementsMatch(t, []string{"client_id", "request_uri"}, keysOf(target.Query()))

	return issuer + target.Path + "?" + target.RawQuery
}

func keysOf(values url.Values) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}

	return keys
}

// authoriseAtTheBank gives the customer number, the OTP and the account at the pages of the bank, and gives the
// redirect to the data recipient.
func authoriseAtTheBank(t *testing.T, browser *labtest.Browser, target string, customer bankCustomer) labtest.WebPage {
	t.Helper()

	first := browser.Open(target)
	require.Equal(t, http.StatusOK, first.Status, first.Body)

	otpPage := browser.Submit(first, "continue", url.Values{"identifier": {customer.customer.CustomerNumber}})
	require.Equal(t, http.StatusOK, otpPage.Status, otpPage.Body)

	otp := labtest.WaitForEmails(t, customer.customer.EmailAddress, 1)[0].OTP(t)
	consent := browser.Submit(otpPage, "continue", url.Values{"otp": {otp}})
	require.Equal(t, http.StatusOK, consent.Status, consent.Body)

	return browser.Submit(consent, "confirm", url.Values{"account": {customer.account.AccountID}})
}

type connection struct {
	ConsentID          string `json:"consentId"`
	BankBrandID        string `json:"bankBrandId"`
	Collecting         bool   `json:"collecting"`
	LastRunFailed      bool   `json:"lastRunFailed"`
	NeedsAttention     bool   `json:"needsAttention"`
	TransactionsShared bool   `json:"transactionsShared"`
	Accounts           []struct {
		AccountID   string `json:"accountId"`
		DisplayName string `json:"displayName"`
	} `json:"accounts"`
}

// collectedConnection polls the connections of the member until the first collection run of the connection ends.
func collectedConnection(t *testing.T, app webApp, consentID string) connection {
	t.Helper()

	var found connection

	require.Eventually(t, func() bool {
		var list struct {
			Connections []connection `json:"connections"`
		}
		app.callFor(http.MethodGet, "/api/connections", nil, http.StatusOK, &list)

		for _, c := range list.Connections {
			if c.ConsentID == consentID {
				found = c
				return !c.Collecting
			}
		}

		return false
	}, labtest.PollLimit, 200*time.Millisecond, "the first collection run of the connection ends")

	return found
}

// connectTheDefaultBank gives the consent of a new member, authorises it at the default bank as the customer, and
// gives the consent ID.
func connectTheDefaultBank(
	t *testing.T, browser *labtest.Browser, app webApp, product softwareProduct, customer bankCustomer,
) string {
	t.Helper()

	bankBrandID := labtest.Env(t, "DATAHOLDER_BRAND_ID")

	signUp(t, app)

	var consent struct {
		ConsentID string `json:"consentId"`
	}
	app.callFor(http.MethodPost, "/api/consents", map[string]any{
		"bankBrandId": bankBrandID, "transactions": true, "sharingPeriodDays": 90, "consentVersion": consentVersion,
	}, http.StatusCreated, &consent)

	var authorisation struct {
		AuthorisationURL string `json:"authorisationUrl"`
	}
	app.callFor(http.MethodPost, "/api/consents/"+consent.ConsentID+"/authorisation", nil, http.StatusOK,
		&authorisation)

	redirect := authoriseAtTheBank(t, browser, bankURL(t, authorisation.AuthorisationURL), customer)
	require.Equal(t, http.StatusSeeOther, redirect.Status, redirect.Body)
	location, err := url.Parse(redirect.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, product.RedirectURIs[0], location.Scheme+"://"+location.Host+location.Path)

	var outcome struct {
		Outcome     string `json:"outcome"`
		BankBrandID string `json:"bankBrandId"`
	}
	app.callFor(http.MethodPost, "/api/authorisation-responses",
		map[string]any{"response": location.Query().Get("response")}, http.StatusOK, &outcome)
	require.Equal(t, "connected", outcome.Outcome)
	assert.Equal(t, bankBrandID, outcome.BankBrandID)

	return consent.ConsentID
}

// This test is the full sequence of a connection: the consent of the member, the registration with the bank when
// the data recipient has none, the pushed authorisation request, the authorisation at the bank, the token exchange
// and the first collection run.
// Verifies: DR-0725, DR-0726, DR-0900, DR-1003
func TestAMemberConnectsTheDefaultBankAndTheDataRecipientCollectsTheSharedData(t *testing.T) {
	product := registeredSoftwareProduct(t)
	browser := labtest.NewBrowser(t)
	app := newWebApp(t, browser, product)
	customer := newBankCustomer(t)
	bankBrandID := labtest.Env(t, "DATAHOLDER_BRAND_ID")

	consentID := connectTheDefaultBank(t, browser, app, product, customer)

	arrangements := labtest.BankArrangements(t, customer.customer.CustomerNumber)
	require.Len(t, arrangements, 1, "the bank has the arrangement of the authorisation")
	assert.Equal(t, product.SoftwareProductID, arrangements[0].SoftwareID)
	assert.Equal(t, []string{customer.account.AccountID}, arrangements[0].AccountIDs)
	assert.Contains(t, arrangements[0].Scopes, "bank:transactions:read")
	assert.Nil(t, arrangements[0].EndedAt)

	collected := collectedConnection(t, app, consentID)
	assert.Equal(t, bankBrandID, collected.BankBrandID)
	assert.False(t, collected.LastRunFailed, "the first collection run succeeded")
	assert.False(t, collected.NeedsAttention)
	assert.True(t, collected.TransactionsShared)
	require.Len(t, collected.Accounts, 1, "the data recipient collected the account of the consent")
	assert.Equal(t, customer.account.DisplayName, collected.Accounts[0].DisplayName)

	var transactions struct {
		Transactions []struct {
			Description string `json:"description"`
			Amount      string `json:"amount"`
		} `json:"transactions"`
	}
	app.callFor(http.MethodGet, "/api/accounts/"+collected.Accounts[0].AccountID+"/transactions", nil,
		http.StatusOK, &transactions)
	require.Len(t, transactions.Transactions, 1, "the data recipient collected the transaction")
	assert.Equal(t, customer.description, transactions.Transactions[0].Description)
	assert.Equal(t, "-4.50", transactions.Transactions[0].Amount)
}
