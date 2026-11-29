//go:build conformance

package dataholder

import (
	"net/http"
	"testing"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// All customer and account data in this file is invented.

func newCustomerWithEmail(t *testing.T, emailAddress string) labtest.BankCustomer {
	t.Helper()

	return labtest.CreateBankCustomer(t, labtest.BankCustomerRequest{
		FirstName:    "Alex",
		LastName:     "Example",
		EmailAddress: emailAddress,
	})
}

func closePath(customerNumber, accountID string) string {
	return labtest.BankAccountsPath(customerNumber) + "/" + accountID + "/close"
}

func withdrawPath(customerNumber, arrangementID string) string {
	return labtest.BankArrangementsPath(customerNumber) + "/" + arrangementID + "/withdraw"
}

func withdrawConsent(t *testing.T, customerNumber, arrangementID string) labtest.BankReply {
	t.Helper()

	return labtest.OperateBank(t, http.MethodPost, withdrawPath(customerNumber, arrangementID), nil)
}
