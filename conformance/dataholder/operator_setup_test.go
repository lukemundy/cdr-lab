//go:build conformance

package dataholder

import (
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
