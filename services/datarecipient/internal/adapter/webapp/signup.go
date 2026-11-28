package webapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// maxBodyBytes is more than each valid body, also with 4 bytes for each character (web-app.md).
const maxBodyBytes = 16 << 10

// The outcomes of an operation, in the span attribute app.outcome. No outcome shows if an address has a member.
type outcome string

const (
	outcomeSucceeded    outcome = "succeeded"
	outcomeRefused      outcome = "refused"
	outcomeLinkNotValid outcome = "link_not_valid"
	outcomeFailed       outcome = "failed"
)

type SignUps interface {
	SignUp(ctx context.Context, address string) error
	Verify(ctx context.Context, verification app.Verification) error
}

type signUpRequest struct {
	Email string `json:"email"`
}

type verificationRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

const badBody = "The request body is not valid. Reload the page and try again."

func signUp(signUps SignUps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request signUpRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		err := signUps.SignUp(r.Context(), request.Email)

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			w.WriteHeader(http.StatusAccepted)
		case writeValidation(w, r, err):
		case errors.Is(err, app.ErrMailNotSent):
			failed(r, err)
			problem.Write(w, http.StatusServiceUnavailable,
				"We could not send the email. Try again in a few minutes.")
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not sign you up. Try again in a few minutes.")
		}
	}
}

func verify(signUps SignUps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request verificationRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		err := signUps.Verify(r.Context(), app.Verification{Token: request.Token, Password: request.Password})

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			w.WriteHeader(http.StatusNoContent)
		case writeValidation(w, r, err):
		case errors.Is(err, app.ErrLinkNotValid):
			setOutcome(r, outcomeLinkNotValid)
			problem.Write(w, http.StatusGone,
				"This link does not work. It is not valid, it has expired or it was used. Sign up again, or sign in.")
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not confirm your email address. Try again in a few minutes.")
		}
	}
}

// writeValidation writes the field errors of a domain.ValidationError, and returns false for each other error.
func writeValidation(w http.ResponseWriter, r *http.Request, err error) bool {
	validation, ok := errors.AsType[domain.ValidationError](err)
	if !ok {
		return false
	}

	setOutcome(r, outcomeRefused)

	errs := make([]problem.FieldError, 0, len(validation.Errors))
	for _, f := range validation.Errors {
		errs = append(errs, problem.FieldError{Pointer: problem.FieldPointer(f.Field), Detail: f.Detail})
	}

	problem.WriteFieldErrors(w, http.StatusBadRequest, "", errs)

	return true
}

func setOutcome(r *http.Request, value outcome) {
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.outcome", string(value)))
}

// failed records only the type of each error in the chain, because the text of an SMTP or a database error can
// contain the email address.
func failed(r *http.Request, err error) {
	setOutcome(r, outcomeFailed)

	span := trace.SpanFromContext(r.Context())
	span.SetStatus(codes.Error, "the operation failed")
	span.SetAttributes(attribute.String("error.type", errorTypes(err)))
}

// errorTypes gives the Go type of each error in the tree of err, for example
// "*fmt.wrapErrors *errors.errorString *net.OpError".
func errorTypes(err error) string {
	types := []string{fmt.Sprintf("%T", err)}

	switch wrapped := err.(type) { //nolint:errorlint // the function walks the tree of err itself
	case interface{ Unwrap() error }:
		if inner := wrapped.Unwrap(); inner != nil {
			types = append(types, errorTypes(inner))
		}
	case interface{ Unwrap() []error }:
		for _, inner := range wrapped.Unwrap() {
			types = append(types, errorTypes(inner))
		}
	}

	return strings.Join(types, " ")
}
