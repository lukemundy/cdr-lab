package banksite

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/app"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/domain"
)

// Customers returns domain.ValidationError and app.ErrEmailAddressUsed from Create, and app.ErrCustomerNotFound from
// Customer and Identify.
// CloseAccountThatEnds returns app.ErrEndsChanged, app.ErrCustomerNotFound, app.ErrAccountNotFound and
// domain.ErrAccountClosed.
type Customers interface {
	Create(ctx context.Context, customer domain.Customer) (domain.Customer, error)
	Customer(ctx context.Context, customerNumber string) (app.CustomerRecord, error)
	Identify(ctx context.Context, identifier string) (app.CustomerRecord, error)
	CloseAccountThatEnds(ctx context.Context, customerNumber, accountID string, ends []string) (domain.Account, error)
}

const (
	// A sign-up, a sign-in or an open is a few hundred bytes.
	maxBodyBytes = 4 << 10
	notSignedIn  = "We could not sign you in. Check your email address or customer number."
	emailInUse   = "A customer with this email address already exists. Sign in, or enter a different email address."
)

// sessions joins the store to the brand's session cookie. Cookies are not isolated by port, so the name includes the
// brand ID: a different bank on the same host has its own cookie.
type sessions struct {
	websession.Sessions[string]
}

const (
	maxSessions     = 10_000
	sessionLifetime = 24 * time.Hour
)

func newSessions(now func() time.Time, brandID string) sessions {
	store := websession.NewStore[string](maxSessions, sessionLifetime, now)

	return sessions{websession.New(store, "bank-session-"+brandID, http.SameSiteStrictMode)}
}

// require responds 403 to a request with no valid session. When the request has a session cookie, the problem has its
// own type, so that the UI can say that the bank signed the consumer out, and the response expires the cookie.
func (s sessions) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := s.SubjectOf(r); !ok {
			s.refuse(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// refuse is require's response, for a handler whose session ended after require.
func (s sessions) refuse(w http.ResponseWriter, r *http.Request) {
	if !s.HasCookie(r) {
		problem.Write(w, http.StatusForbidden, "Sign in to online banking to see this page.")
		return
	}

	s.Expire(w)
	problem.WriteSessionEnded(w, http.StatusForbidden, "The bank signed you out. Sign in again.")
}

// reserve reserves a place for a sign-in or a sign-up, which replaces the request's session. It writes 503 when the
// store is full.
func (s sessions) reserve(w http.ResponseWriter, r *http.Request) (*websession.Place[string], bool) {
	place, err := s.Reserve(r)
	if err != nil {
		writeFull(w)
		return nil, false
	}

	return place, true
}

func writeFull(w http.ResponseWriter) {
	problem.Write(w, http.StatusServiceUnavailable, "The bank cannot sign you in now. Try again later.")
}

type customerCreate struct {
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	EmailAddress string `json:"emailAddress"`
}

type sessionCustomer struct {
	CustomerNumber string `json:"customerNumber"`
	FirstName      string `json:"firstName,omitempty"`
	LastName       string `json:"lastName"`
}

func sessionCustomerOf(c domain.Customer) sessionCustomer {
	return sessionCustomer{CustomerNumber: c.CustomerNumber, FirstName: c.FirstName, LastName: c.LastName}
}

func signUp(customers Customers, s sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A pointer is nil after the JSON null, which decodes into a struct with no error.
		var request *customerCreate

		err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request)
		if err != nil || request == nil {
			problem.WriteBodyRefusal(w, err,
				"The request body must be a JSON object with only firstName, lastName and emailAddress.")

			return
		}

		place, ok := s.reserve(w, r)
		if !ok {
			return
		}
		defer place.Release()

		created, err := customers.Create(r.Context(), domain.Customer{
			FirstName: request.FirstName, LastName: request.LastName, EmailAddress: request.EmailAddress,
		})
		if err != nil {
			writeSignUpError(w, r, err)
			return
		}

		s.Start(w, place, created.CustomerNumber)
		jsonhttp.Write(w, http.StatusCreated, sessionCustomerOf(created))
	})
}

// fieldTexts are for a consumer, who reads the page labels and not the field names.
var fieldTexts = map[string]string{
	"firstName": fmt.Sprintf(
		"Enter a first name of %d characters or fewer, or leave the first name empty.", domain.MaxNameCharacters,
	),
	"lastName":     fmt.Sprintf("Enter a last name of 1 to %d characters.", domain.MaxNameCharacters),
	"emailAddress": "Enter an email address, for example name@example.test.",
}

func writeSignUpError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, app.ErrEmailAddressUsed) {
		problem.WriteFieldErrors(w, http.StatusConflict, "", []problem.FieldError{{
			Pointer: problem.FieldPointer("emailAddress"), Detail: emailInUse,
		}})

		return
	}

	var invalid domain.ValidationError
	if !errors.As(err, &invalid) {
		problem.WriteUnexpected(w, r, err, notCompleted)
		return
	}

	errs := make([]problem.FieldError, 0, len(invalid.Errors))
	for _, f := range invalid.Errors {
		text, ok := fieldTexts[f.Field]
		if !ok {
			text = "Check this value."
		}

		errs = append(errs, problem.FieldError{Pointer: problem.FieldPointer(f.Field), Detail: text})
	}

	problem.WriteFieldErrors(w, http.StatusBadRequest, "", errs)
}

// signInRequest has no password: the UI does not send one, and a body with a password field is not valid.
type signInRequest struct {
	// Identifier is the email address or the customer number.
	Identifier string `json:"identifier"`
}

func signIn(customers Customers, s sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request *signInRequest

		err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &request)
		if err != nil || request == nil {
			problem.WriteBodyRefusal(w, err, "The request body must be a JSON object with only identifier.")
			return
		}

		place, ok := s.reserve(w, r)
		if !ok {
			return
		}
		defer place.Release()

		record, err := customers.Identify(r.Context(), request.Identifier)
		if errors.Is(err, app.ErrCustomerNotFound) {
			problem.WriteFieldErrors(w, http.StatusBadRequest, notSignedIn, []problem.FieldError{{
				Pointer: problem.FieldPointer("identifier"), Detail: notSignedIn,
			}})

			return
		}

		if err != nil {
			problem.WriteUnexpected(w, r, err, notCompleted)
			return
		}

		s.Start(w, place, record.Customer.CustomerNumber)
		w.WriteHeader(http.StatusNoContent)
	})
}

func readSession(customers Customers, s sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		customerNumber, ok := s.SubjectOf(r)
		if !ok {
			s.refuse(w, r)
			return
		}

		record, err := customers.Customer(r.Context(), customerNumber)
		if err != nil {
			writeAccountError(w, r, s, err)
			return
		}

		jsonhttp.Write(w, http.StatusOK, sessionCustomerOf(record.Customer))
	})
}

// signOut needs no session: the consumer is always signed out afterwards.
func signOut(s sessions) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.EndOf(r)
		s.Expire(w)
		w.WriteHeader(http.StatusNoContent)
	})
}
