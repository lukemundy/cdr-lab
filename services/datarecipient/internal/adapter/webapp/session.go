package webapp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const (
	// MaxSessions and SessionLifetime are the limits of the session store (sign-in.md).
	MaxSessions     = 10_000
	SessionLifetime = 24 * time.Hour

	notSignedIn = "We could not sign you in. Check your email address and password. " +
		"If you signed up, confirm your email address first."
	resetLinkNotValid = "This link does not work. It is not valid, it has expired or it was used. Ask for a new link."
)

// SignIns gives app.ErrNotSignedIn for an unknown address and for an incorrect password.
type SignIns interface {
	SignIn(ctx context.Context, address, password string) (int64, error)
}

type Resets interface {
	Request(ctx context.Context, address string) error
	Reset(ctx context.Context, verification app.Verification) error
}

type signInRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// sessions joins the store to the session cookie of the brand. Cookies are not isolated by port, so the name has the
// brand ID: a different brand on the same host has a cookie of its own.
type sessions struct {
	websession.Sessions[int64]
}

func newSessions(store *websession.Store[int64], brandID string) sessions {
	// Lax, so that the browser sends the cookie at the return from a data holder.
	return sessions{websession.New(store, "member-session-"+brandID, http.SameSiteLaxMode)}
}

func (s sessions) session(r *http.Request) (app.Session, bool) {
	memberID, id, ok := s.SessionOf(r)

	return app.Session{MemberID: memberID, ID: id}, ok
}

// refuse gives 403 to a request with no valid session. With a session cookie, the problem has a type of its own, so
// that the web app can say that the data recipient signed the member out, and the response expires the cookie.
func (s sessions) refuse(w http.ResponseWriter, r *http.Request) {
	if !s.HasCookie(r) {
		problem.Write(w, http.StatusForbidden, "Sign in to see this page.")
		return
	}

	s.Expire(w)
	problem.WriteSessionEnded(w, http.StatusForbidden, "We signed you out. Sign in again.")
}

func signIn(signIns SignIns, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request signInRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		place, err := s.Reserve(r)
		if err != nil {
			failed(r, err)
			problem.Write(w, http.StatusServiceUnavailable, "We cannot sign you in now. Try again in a few minutes.")

			return
		}
		defer place.Release()

		memberID, err := signIns.SignIn(r.Context(), request.Email, request.Password)

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			s.Start(w, place, memberID)
			w.WriteHeader(http.StatusNoContent)
		case errors.Is(err, app.ErrNotSignedIn):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusBadRequest, notSignedIn)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not sign you in. Try again in a few minutes.")
		}
	}
}

func readSession(s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.SubjectOf(r); !ok {
			s.refuse(w, r)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// signOut needs no session: the member is signed out after it in each case.
func signOut(s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.EndOf(r)
		s.Expire(w)
		w.WriteHeader(http.StatusNoContent)
	}
}

func requestReset(resets Resets) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request signUpRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		err := resets.Request(r.Context(), request.Email)

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			w.WriteHeader(http.StatusAccepted)
		case writeValidation(w, r, err):
		case errors.Is(err, app.ErrMailNotSent):
			mailFailed(r, err)
			w.WriteHeader(http.StatusAccepted)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not send the email. Try again in a few minutes.")
		}
	}
}

func reset(resets Resets) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request verificationRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		err := resets.Reset(r.Context(), app.Verification{Token: request.Token, Password: request.Password})

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			w.WriteHeader(http.StatusNoContent)
		case writeValidation(w, r, err):
		case errors.Is(err, app.ErrLinkNotValid):
			setOutcome(r, outcomeLinkNotValid)
			problem.Write(w, http.StatusGone, resetLinkNotValid)
		case errors.Is(err, app.ErrMailNotSent):
			mailFailed(r, err)
			w.WriteHeader(http.StatusNoContent)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not change your password. Try again in a few minutes.")
		}
	}
}

// mailFailed records an email that failed after the operation succeeded. The outcome stays the same for each
// address, and the error status is for the operator (non-functional-requirements.md).
func mailFailed(r *http.Request, err error) {
	setOutcome(r, outcomeSucceeded)

	span := trace.SpanFromContext(r.Context())
	span.SetStatus(codes.Error, "the email was not sent")
	span.SetAttributes(attribute.String("error.type", problem.ErrorTypes(err)))
}
