package smtpmail

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const scope = "github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"

// The outcomes of a send of a notification in telemetry.
const (
	outcomeSent   = "sent"
	outcomeFailed = "failed"
)

// Notifier sends the emails of the notifications area, each in a span with the kind and the outcome of the send
// (services/datarecipient/design/notifications.md, DR-1300). The span has no address and no ID.
type Notifier struct {
	Mailer Mailer
}

var _ app.NotificationMailer = Notifier{}

func (n Notifier) SendNotification(
	ctx context.Context, kind domain.NotificationKind, to string, message domain.Email,
) error {
	ctx, span := otel.Tracer(scope).Start(ctx, "send notification", trace.WithAttributes(
		attribute.String("app.notification.kind", string(kind)),
	))
	defer span.End()

	err := n.Mailer.Send(ctx, to, message)
	if err != nil {
		// No description and no error text: the text of an SMTP error can contain the address.
		span.SetStatus(codes.Error, "")
		span.SetAttributes(attribute.String("app.notification.outcome", outcomeFailed), semconv.ErrorType(err))

		return err
	}

	span.SetAttributes(attribute.String("app.notification.outcome", outcomeSent))

	return nil
}
