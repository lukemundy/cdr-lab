package webapp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type Withdrawals interface {
	Withdraw(ctx context.Context, memberID int64, consentID string) (app.WithdrawalResult, error)
}

// withdrawConsent gives 204 also when the revocation at the bank fails, because the withdrawal is recorded
// (services/datarecipient/design/consent.md, DR-1200).
func withdrawConsent(withdrawals Withdrawals, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		result, err := withdrawals.Withdraw(r.Context(), memberID, r.PathValue("consentId"))

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			recordWithdrawal(r, domain.WithdrawnOnDashboard, result)
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, domain.ErrConsentNotFound):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, "We cannot find this consent. Go back to your data sharing.")
		case errors.Is(err, domain.ErrConsentEnded):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusConflict, "This consent changed. Look at your data sharing again.")
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not stop the sharing. Try again in a few minutes.")
		}
	}
}

// recordWithdrawal logs only the types of an error, because the text of an error can contain the
// cdr_arrangement_id (DR-1195).
func recordWithdrawal(r *http.Request, method domain.WithdrawalMethod, result app.WithdrawalResult) {
	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(attribute.String("app.withdrawal.method", string(method)))

	if result.Revocation != app.RevocationNone {
		span.SetAttributes(attribute.String("app.revocation.outcome", string(result.Revocation)))
	}

	if result.EndError != nil {
		slog.WarnContext(r.Context(), "the end of the arrangement failed; the end of consents tries again",
			"error.type", problem.ErrorTypes(result.EndError))
	}

	recordReceipt(r, result.ReceiptError)
}

// recordReceipt records a CDR receipt that did not go, with no change to the response
// (services/datarecipient/design/notifications.md, DR-1286). The text of an SMTP error can contain the address.
func recordReceipt(r *http.Request, err error) {
	if err == nil {
		return
	}

	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.receipt.outcome", "failed"))
	slog.WarnContext(r.Context(), "the CDR receipt did not go; the job sends it later",
		"error.type", problem.ErrorTypes(err))
}
