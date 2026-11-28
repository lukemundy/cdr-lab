package root

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func call(
	t *testing.T, listener httpserver.Listener, method, path, body string, status int, cookies ...*http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, "https://"+webAppHost+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	for _, c := range cookies {
		req.AddCookie(c)
	}

	rec := httptest.NewRecorder()
	listener.Handler.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, "%s %s: %s", method, path, rec.Body.String())

	return rec
}

func signInBody(address, password string) string {
	return `{"email": "` + address + `", "password": "` + password + `"}`
}

// The values are invented, with values that a span has no other reason to contain. The comparison has no difference
// for upper and lower case.
// Verifies: DR-0001, DR-0002, DR-0003, DR-0448, DR-0514
func TestTheSignInAndTheResetPutNoSecretOrEmailAddressInTheSpansMetricsOrLogs(t *testing.T) {
	server := emailtest.NewServer(t)
	web, passwordHash := webAppWithMail(t, server)

	const (
		address = "Quoll.Dunnart@Mail.test"
		chosen  = "quokka numbat potoroo"
		renewed = "bandicoot echidna wallaby"
	)

	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+verificationToken(t, server)+`", "password": "`+chosen+`"}`, http.StatusNoContent)

	oldHash := passwordHash("quoll.dunnart@mail.test")

	spans, metrics, logs := recordTelemetry(t)

	session := call(t, web, http.MethodPost, "/api/session", signInBody(address, chosen), http.StatusNoContent).
		Result().Cookies()[0]
	call(t, web, http.MethodPost, "/api/session", signInBody(address, "an incorrect password"), http.StatusBadRequest)
	call(t, web, http.MethodPost, "/api/session", signInBody("wallaby.unknown@mail.test", chosen),
		http.StatusBadRequest)

	call(t, web, http.MethodPost, "/api/password-resets", `{"email": "`+address+`"}`, http.StatusAccepted)
	token := verificationToken(t, server)
	call(t, web, http.MethodPost, "/api/password-resets", `{"email": "wallaby.unknown@mail.test"}`,
		http.StatusAccepted)
	call(t, web, http.MethodPost, "/api/password-resets/confirmation",
		`{"token": "`+token+`", "password": "`+renewed+`"}`, http.StatusNoContent)
	<-server.Messages

	call(t, web, http.MethodGet, "/api/session", "", http.StatusForbidden, session)
	call(t, web, http.MethodPost, "/api/session", signInBody(address, chosen), http.StatusBadRequest)
	call(t, web, http.MethodPost, "/api/session", signInBody(address, renewed), http.StatusNoContent)

	server.RefuseRecipients()
	call(t, web, http.MethodPost, "/api/password-resets", `{"email": "`+address+`"}`, http.StatusAccepted)

	hash, ok := domain.HashToken(token)
	require.True(t, ok)

	secrets := []string{
		address,
		"quoll.dunnart",
		"wallaby.unknown",
		chosen,
		renewed,
		token,
		session.Value,
		oldHash,
		passwordHash(
			"quoll.dunnart@mail.test",
		),
		hex.EncodeToString(hash[:]),
		base64.StdEncoding.EncodeToString(hash[:]),
	}

	var (
		spanTexts []string
		mailError int
	)

	outcomes := map[string]int{}

	for _, span := range spans.Ended() {
		parts := []string{span.Name(), span.Status().Description}
		for _, a := range span.Attributes() {
			parts = append(parts, a.Value.String())
			if a.Key == "app.outcome" {
				outcomes[a.Value.AsString()]++

				if span.Status().Code == codes.Error {
					mailError++
				}
			}
		}

		for _, e := range span.Events() {
			parts = append(parts, e.Name)
			for _, a := range e.Attributes {
				parts = append(parts, a.Value.String())
			}
		}

		spanTexts = append(spanTexts, strings.Join(parts, "\n"))
	}

	var rm metricdata.ResourceMetrics
	require.NoError(t, metrics.Collect(t.Context(), &rm))

	for name, text := range map[string]string{
		"spans": strings.Join(spanTexts, "\n"), "metrics": fmt.Sprintf("%+v", rm), "logs": logs.String(),
	} {
		for _, secret := range secrets {
			assert.NotContains(t, strings.ToLower(text), strings.ToLower(secret), name)
		}
	}

	assert.Equal(t, map[string]int{"succeeded": 6, "refused": 3}, outcomes)
	assert.Equal(t, 1, mailError, "the span of the reset request with a failed email has the error status")
}
