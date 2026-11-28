package root

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
)

// The values are invented, with values that a span has no other reason to contain.
// Verifies: DR-0002, DR-0003
func TestTheMemberDetailsAreNotInTheSpansMetricsOrLogs(t *testing.T) {
	// The global providers take effect on the tracers and the meters that exist only at the first change, so the
	// change is before the web app.
	spans, metrics, logs := recordTelemetry(t)
	server := emailtest.NewServer(t)
	web, _ := webAppWithMail(t, server)

	const (
		address = "Potoroo.Bettong@Mail.test"
		chosen  = "quokka numbat potoroo"
	)

	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+verificationToken(t, server)+`", "password": "`+chosen+`"}`, http.StatusNoContent)

	session := call(t, web, http.MethodPost, "/api/session", signInBody(address, chosen), http.StatusNoContent).
		Result().Cookies()[0]
	call(t, web, http.MethodGet, "/api/member-details", "", http.StatusNotFound, session)
	call(t, web, http.MethodPut, "/api/member-details", `{"givenNames": "Quendaword", "familyName": "Bilbyword",
		"oneName": false, "dateOfBirth": "2015-07-23", "mobileNumber": "0499 871 236", "unit": "Unitword",
		"streetNumber": "PO Box 5813", "streetName": "Streetword", "suburb": "Suburbword", "state": "TAS",
		"postcode": "7469"}`, http.StatusBadRequest, session)
	call(t, web, http.MethodPut, "/api/member-details", `{"givenNames": "Quendaword", "familyName": "Bilbyword",
		"oneName": false, "dateOfBirth": "1987-07-23", "mobileNumber": "0499 871 236", "unit": "Unitword",
		"streetNumber": "5813", "streetName": "Streetword", "suburb": "Suburbword", "state": "TAS",
		"postcode": "7469"}`, http.StatusNoContent, session)
	call(t, web, http.MethodGet, "/api/member-details", "", http.StatusOK, session)

	outcomes := assertNoSecretInTelemetry(t, spans, metrics, logs, []string{
		"Quendaword", "Bilbyword", "2015-07-23", "1987-07-23", "1987", "0499", "871 236", "61499871236", "Unitword",
		"5813", "Streetword", "Suburbword", "7469", address,
	})

	assert.Equal(t, map[string]int{"succeeded": 4, "refused": 1}, outcomes, "the sign-up, the sign-in and the saves")
}
