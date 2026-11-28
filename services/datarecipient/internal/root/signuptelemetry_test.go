package root

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func recordTelemetry(t *testing.T) (*tracetest.SpanRecorder, *sdkmetric.ManualReader, *bytes.Buffer) {
	t.Helper()

	spans := tracetest.NewSpanRecorder()
	metrics := sdkmetric.NewManualReader()
	previousTracer, previousMeter, previousLogger := otel.GetTracerProvider(), otel.GetMeterProvider(), slog.Default()

	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(metrics)))

	var logs bytes.Buffer

	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))

	t.Cleanup(func() {
		otel.SetTracerProvider(previousTracer)
		otel.SetMeterProvider(previousMeter)
		slog.SetDefault(previousLogger)
	})

	return spans, metrics, &logs
}

// webAppWithMail gives the web app listener of a configuration with the SMTP server, and the pool of its database.
func webAppWithMail(t *testing.T, server *emailtest.Server) (httpserver.Listener, func(string) string) {
	t.Helper()

	setServe(t)
	t.Setenv("SMTP_ADDRESS", server.Address)

	cfg, err := loadConfig()
	require.NoError(t, err)

	pair, err := tls.LoadX509KeyPair(cfg.webAppCert.cert, cfg.webAppCert.key)
	require.NoError(t, err)
	cert, err := cds.NewServerCertificate(t.Context(), "web app", pair)
	require.NoError(t, err)

	pool := databasetest.New(t)
	require.NoError(t, migrate(t.Context(), pool))

	signUps, err := newSignUps(pool, cfg)
	require.NoError(t, err)

	got, err := listeners(pool, cfg, cert, ui, signUps)
	require.NoError(t, err)

	passwordHash := func(key string) string {
		var hash string
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT password_hash FROM members WHERE email_key = $1", key).
			Scan(&hash))

		return hash
	}

	return got[1], passwordHash
}

func postJSON(t *testing.T, listener httpserver.Listener, path, body string, status int) {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+webAppHost+path,
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	listener.Handler.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, "%s: %s", path, rec.Body.String())
}

// verificationToken reads the token from the text part of the next email.
func verificationToken(t *testing.T, server *emailtest.Server) string {
	t.Helper()

	text := emailtest.Parse(t, <-server.Messages).Text
	_, after, ok := strings.Cut(text, "#token=")
	require.True(t, ok, text)

	token, _, _ := strings.Cut(after, "\r\n")

	return token
}

// The values are invented, with values that a span has no other reason to contain. The comparison has no difference
// for upper and lower case.
// Verifies: DR-0001, DR-0002, DR-0003
func TestTheSignUpPutsNoPasswordTokenOrEmailAddressInTheSpansMetricsOrLogs(t *testing.T) {
	spans, metrics, logs := recordTelemetry(t)
	server := emailtest.NewServer(t)
	web, passwordHash := webAppWithMail(t, server)

	const (
		address  = "Bilby.Wombat@Mail.test"
		password = "quokka numbat potoroo"
	)

	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	first := verificationToken(t, server)
	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	second := verificationToken(t, server)

	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+first+`", "password": "bilby.wombat@mail.test"}`, http.StatusBadRequest)
	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+first+`", "password": "`+password+`"}`, http.StatusNoContent)
	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+second+`", "password": "`+password+`"}`, http.StatusGone)

	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	<-server.Messages

	server.RefuseRecipients()
	postJSON(t, web, "/api/sign-ups", `{"email": "numbat.unknown@mail.test"}`, http.StatusServiceUnavailable)

	secrets := []string{address, "bilby.wombat", "numbat.unknown", password, first, second, passwordHash(
		"bilby.wombat@mail.test")}
	for _, token := range []string{first, second} {
		hash, ok := domain.HashToken(token)
		require.True(t, ok)
		secrets = append(secrets, hex.EncodeToString(hash[:]), base64.StdEncoding.EncodeToString(hash[:]))
	}

	var spanTexts []string

	outcomes := map[string]int{}

	for _, span := range spans.Ended() {
		parts := []string{span.Name(), span.Status().Description}
		for _, a := range span.Attributes() {
			parts = append(parts, a.Value.Emit())
			if a.Key == "app.outcome" {
				outcomes[a.Value.AsString()]++
			}
		}

		for _, e := range span.Events() {
			parts = append(parts, e.Name)
			for _, a := range e.Attributes {
				parts = append(parts, a.Value.Emit())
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

	assert.Equal(t, map[string]int{"succeeded": 4, "refused": 1, "link_not_valid": 1, "failed": 1}, outcomes)
}
