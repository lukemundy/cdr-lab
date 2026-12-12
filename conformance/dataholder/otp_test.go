//go:build conformance

package dataholder

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// account is a customer of the bank with their own email address, in that customer's browser.
type account struct {
	t        *testing.T
	customer labtest.BankCustomer
	browser  *labtest.Browser
}

func newAccount(t *testing.T) account {
	t.Helper()

	address := strings.ToLower(rand.Text()) + "@mail.test"

	return account{t: t, customer: newCustomerWithEmail(t, address), browser: labtest.NewBrowser(t)}
}

var accountNumbers atomic.Int64

// newAccountNumber returns a different account number at each call. The other tests use account numbers that do not
// start with 8.
func newAccountNumber() string {
	return strconv.FormatInt(80_000_000+accountNumbers.Add(1), 10)
}

// newEligibleAccount returns a customer with an open account, because a customer without an open account cannot give
// consent.
func newEligibleAccount(t *testing.T) account {
	t.Helper()

	customer := newAccount(t)
	customer.addAccount("Everyday", newAccountNumber())

	return customer
}

// identify starts a software product flow, submits the customer number and returns the OTP page.
func (a account) identify(client registeredClient, claims map[string]any) labtest.WebPage {
	a.t.Helper()

	return a.identifyWith(client, claims, a.customer.CustomerNumber)
}

// identifyWith starts a software product flow, submits the identifier and returns the OTP page.
func (a account) identifyWith(client registeredClient, claims map[string]any, identifier string) labtest.WebPage {
	a.t.Helper()

	first := a.browser.Open(client.authorisationURL(a.t, claims))
	require.Equal(a.t, http.StatusOK, first.Status, first.Body)

	otpPage := a.browser.Submit(first, "continue", url.Values{"identifier": {identifier}})
	require.Equal(a.t, http.StatusOK, otpPage.Status, otpPage.Body)

	return otpPage
}

// otps returns the OTP from each email to the customer, oldest first, once the customer has the expected number of
// emails.
func (a account) otps(want int) []string {
	a.t.Helper()

	emails := labtest.WaitForEmails(a.t, a.customer.EmailAddress, want)

	otps := make([]string, len(emails))
	for i, email := range emails {
		otps[i] = email.OTP(a.t)
	}

	return otps
}

func isOTPPage(p labtest.WebPage) bool {
	return strings.Contains(p.Body, `name="otp"`)
}

func TestACustomerNumberGetsAnOTPByEmailAndTheOTPPage(t *testing.T) {
	client := registered(t, registrationTestProduct)
	customer := newAccount(t)

	otpPage := customer.identify(client, client.requestObjectClaims())

	assert.True(t, isOTPPage(otpPage), otpPage.Body)
	assert.Contains(t, otpPage.Body, "valid for 5 minutes", "the page gives the time for which the OTP is valid")
	assert.NotContains(t, otpPage.Body, customer.customer.EmailAddress)
	assert.NotContains(t, otpPage.Body, "<a ")

	emails := labtest.EmailsTo(t, customer.customer.EmailAddress)
	require.Len(t, emails, 1)
	assert.Regexp(t, `^[0-9]{6}$`, emails[0].OTP(t))
	assert.Contains(t, emails[0].Text, recipientBrandName)
	assert.Contains(t, emails[0].Text, "valid for 5 minutes")
	assert.Contains(t, emails[0].Text, "only for sharing your data")
	assert.Contains(t, emails[0].Text, recipientBrandName+" doesn't need your password",
		"the email says that the data recipient does not need the password of the consumer")
	assert.NotContains(t, otpPage.Body, emails[0].OTP(t), "the page does not show the OTP")
}

func TestTheCorrectOTPIsAcceptedOneTimeAndOnlyInItsFlow(t *testing.T) {
	client := registered(t, registrationTestProduct)

	t.Run("accepted", func(t *testing.T) {
		customer := newAccount(t)
		otpPage := customer.identify(client, client.requestObjectClaims())

		next := customer.browser.Submit(otpPage, "continue", url.Values{"otp": {customer.otps(1)[0]}})

		require.Equal(t, http.StatusOK, next.Status, next.Body)
		assert.False(t, isOTPPage(next), "the response is not the OTP page")
		assert.Empty(t, next.Header.Get("Location"), "the response is not a redirect")
	})

	t.Run("refused in a different flow", func(t *testing.T) {
		customer := newAccount(t)
		customer.identify(client, client.requestObjectClaims())
		first := customer.otps(1)[0]

		other := account{t: t, customer: customer.customer, browser: labtest.NewBrowser(t)}
		otherPage := other.identify(client, client.requestObjectClaims())
		second := customer.otps(2)[1]
		require.NotEqual(t, first, second, "this test needs two different OTPs; run it again")

		refused := other.browser.Submit(otherPage, "continue", url.Values{"otp": {first}})

		assert.True(t, isOTPPage(refused), refused.Body)
		assert.Contains(t, refused.Body, "correct or is no longer valid")
	})
}

func TestANewOTPMakesThePreviousOneNotValidAndTheFlowSends3AtMost(t *testing.T) {
	client := registered(t, registrationTestProduct)
	customer := newAccount(t)
	otpPage := customer.identify(client, client.requestObjectClaims())

	second := customer.browser.Submit(otpPage, "resend", nil)
	require.True(t, isOTPPage(second), second.Body)

	otps := customer.otps(2)
	require.NotEqual(t, otps[0], otps[1], "this test needs two different OTPs; run it again")

	old := customer.browser.Submit(second, "continue", url.Values{"otp": {otps[0]}})
	assert.Contains(t, old.Body, "correct or is no longer valid", "the first OTP is not valid after the second")

	third := customer.browser.Submit(old, "resend", nil)
	customer.otps(3)
	assert.NotContains(t, third.Body, `value="resend"`, "the page has no control for a fourth OTP")

	_, token := third.Form(t)
	target, _ := third.Form(t)
	fourth := customer.browser.Post(target, url.Values{"csrf_token": {token}, "action": {"resend"}})
	require.True(t, isOTPPage(fourth), fourth.Body)

	otps = customer.otps(3)
	accepted := customer.browser.Submit(fourth, "continue", url.Values{"otp": {otps[2]}})
	assert.False(t, isOTPPage(accepted), "the third OTP is accepted: %s", accepted.Body)
}

func TestTheEmailAddressInADifferentCaseGetsAnOTPByEmailAndAuthenticatesTheCustomer(t *testing.T) {
	client := registered(t, registrationTestProduct)
	customer := newEligibleAccount(t)

	otpPage := customer.identifyWith(
		client,
		client.requestObjectClaims(),
		strings.ToUpper(customer.customer.EmailAddress),
	)

	require.True(t, isOTPPage(otpPage), otpPage.Body)
	assert.NotContains(t, strings.ToLower(otpPage.Body), customer.customer.EmailAddress)

	consent := customer.browser.Submit(otpPage, "continue", url.Values{"otp": {customer.otps(1)[0]}})

	require.Equal(t, http.StatusOK, consent.Status, consent.Body)
	assert.False(t, isOTPPage(consent), "the OTP authenticates the customer of the email address")
	assert.Contains(t, consent.Body, "Everyday", "the consent page shows the account of the customer")
}

func TestAnIdentifierThatNoCustomerHasGetsTheSameOTPPageAndNoEmail(t *testing.T) {
	client := registered(t, registrationTestProduct)
	customer := newAccount(t)
	knownPage := customer.identify(client, client.requestObjectClaims())
	customer.otps(1)

	for name, identifier := range map[string]string{
		// The data holder creates only 8-digit customer numbers.
		"customer number": "000000000",
		"email address":   "nobody." + strings.ToLower(rand.Text()) + "@mail.test",
	} {
		t.Run(name, func(t *testing.T) {
			before := labtest.EmailCount(t)
			browser := labtest.NewBrowser(t)
			first := browser.Open(client.authorisationURL(t, client.requestObjectClaims()))
			unknownPage := browser.Submit(first, "continue", url.Values{"identifier": {identifier}})

			require.Equal(t, http.StatusOK, unknownPage.Status, unknownPage.Body)
			assert.Equal(t, labtest.WithoutFormValues(knownPage.Body), labtest.WithoutFormValues(unknownPage.Body))
			assert.Equal(t, before, labtest.EmailCount(t), "the data holder sent no email")

			refused := browser.Submit(unknownPage, "continue", url.Values{"otp": {"000000"}})
			assert.True(t, isOTPPage(refused), refused.Body)
		})
	}
}

func TestTheThirdIncorrectOTPGivesTheSoftwareProductAnAccessDeniedResponse(t *testing.T) {
	client := registered(t, registrationTestProduct)
	customer := newAccount(t)
	claims := client.requestObjectClaims()
	page := customer.identify(client, claims)
	// A 5-digit entry is never the OTP.
	wrong := url.Values{"otp": {"00000"}}

	page = customer.browser.Submit(page, "continue", wrong)
	require.True(t, isOTPPage(page), page.Body)
	page = customer.browser.Submit(page, "continue", wrong)
	require.True(t, isOTPPage(page), page.Body)

	third := customer.browser.Submit(page, "continue", wrong)

	client.requireAccessDenied(t, third, claims["state"])
}

func TestACancelAfterTheCustomerNumberGivesAnAccessDeniedResponse(t *testing.T) {
	client := registered(t, registrationTestProduct)

	t.Run("OTP page", func(t *testing.T) {
		customer := newAccount(t)
		claims := client.requestObjectClaims()
		otpPage := customer.identify(client, claims)

		client.requireAccessDenied(t, customer.browser.Submit(otpPage, "cancel", nil), claims["state"])
	})

	t.Run("page after the correct OTP", func(t *testing.T) {
		customer := newAccount(t)
		claims := client.requestObjectClaims()
		otpPage := customer.identify(client, claims)
		next := customer.browser.Submit(otpPage, "continue", url.Values{"otp": {customer.otps(1)[0]}})

		client.requireAccessDenied(t, customer.browser.Submit(next, "cancel", nil), claims["state"])
	})
}
