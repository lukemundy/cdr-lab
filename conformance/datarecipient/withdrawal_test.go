//go:build conformance

package datarecipient

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// The test waits for the first collection run, so that the withdrawal ends a connection that has collected data.
// Verifies: CONF-0071, DR-1105, DR-1182, DR-1193, DR-1196, DR-1198
func TestAMemberWithdrawsAConnectionAndTheBankEndsTheArrangement(t *testing.T) {
	product := registeredSoftwareProduct(t)
	browser := labtest.NewBrowser(t)
	app := newWebApp(t, browser, product)
	customer := newBankCustomer(t)

	consentID := connectTheDefaultBank(t, browser, app, product, customer)
	collectedConnection(t, app, consentID)

	app.callFor(http.MethodPost, "/api/consents/"+consentID+"/withdrawal", nil, http.StatusNoContent, nil)

	arrangements := labtest.BankArrangements(t, customer.customer.CustomerNumber)
	require.Len(t, arrangements, 1)
	assert.NotNil(t, arrangements[0].EndedAt, "the bank ended the arrangement in the request of the withdrawal")
	assert.Equal(t, "REVOKED_BY_DATA_RECIPIENT", arrangements[0].EndReason)

	var list struct {
		Connections []connection `json:"connections"`
	}
	app.callFor(http.MethodGet, "/api/connections", nil, http.StatusOK, &list)
	assert.Empty(t, list.Connections, "the home page does not show the withdrawn connection")

	app.callFor(http.MethodPost, "/api/consents/"+consentID+"/withdrawal", nil, http.StatusConflict, nil)
}
