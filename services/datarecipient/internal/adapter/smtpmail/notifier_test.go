package smtpmail_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func receipt(kind domain.NotificationKind) domain.Receipt {
	return domain.Receipt{
		Kind: kind, BankName: "Wattle Bank",
		Choices: domain.ConsentChoices{
			BankBrandID: "wattle", Scopes: []string{domain.ScopeAccountsBasic, domain.ScopeTransactions},
			SharingDays: 90, ConsentVersion: domain.ConsentTextVersion,
		},
		AgreedAt:    time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC),
		ExpiresAt:   time.Date(2027, 2, 28, 8, 0, 0, 0, time.UTC),
		WithdrawnAt: time.Date(2026, 12, 1, 22, 30, 0, 0, time.UTC),
	}
}

func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()

	spans := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()

	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	return spans
}

func spanAttributes(span sdktrace.ReadOnlySpan) map[string]string {
	attributes := map[string]string{}
	for _, a := range span.Attributes() {
		attributes[string(a.Key)] = a.Value.String()
	}

	return attributes
}

// Verifies: DR-1300
func TestEachSendOfANotificationHasASpanWithTheKindAndTheOutcome(t *testing.T) {
	spans := recordSpans(t)
	server := emailtest.NewServer(t)
	mailer, err := smtpmail.New(email.Settings{SMTPAddress: server.Address, From: "no-reply@sorrel.test"}, sorrel)
	require.NoError(t, err)

	message := sorrelLinks.ReceiptEmail(receipt(domain.ReceiptOfConsent))
	require.NoError(t, smtpmail.Notifier{Mailer: mailer}.SendNotification(
		t.Context(), domain.ReceiptOfConsent, "name@example.test", message))
	assert.Equal(t, "Your CDR receipt from Sorrel", emailtest.Parse(t, <-server.Messages).Header.Get("Subject"))

	require.Len(t, spans.Ended(), 1)
	span := spans.Ended()[0]
	assert.Equal(t, "send notification", span.Name())
	assert.Equal(t, map[string]string{
		"app.notification.kind": "receipt_consent", "app.notification.outcome": "sent",
	}, spanAttributes(span))

	down, err := smtpmail.New(email.Settings{SMTPAddress: "127.0.0.1:1", From: "no-reply@sorrel.test"}, sorrel)
	require.NoError(t, err)
	require.Error(t, smtpmail.Notifier{Mailer: down}.SendNotification(
		t.Context(), domain.ReceiptOfWithdrawal, "name@example.test", message))

	failed := spans.Ended()[1]
	assert.Equal(t, codes.Error, failed.Status().Code)
	assert.Empty(t, failed.Status().Description)
	attributes := spanAttributes(failed)
	assert.Equal(t, "receipt_withdrawal", attributes["app.notification.kind"])
	assert.Equal(t, "failed", attributes["app.notification.outcome"])
	assert.NotEmpty(t, attributes["error.type"])

	for _, span := range spans.Ended() {
		for _, value := range spanAttributes(span) {
			assert.NotContains(t, value, "name@example.test")
		}
	}
}
