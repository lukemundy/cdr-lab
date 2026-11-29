package publicapi

import (
	"context"
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// RevocationPath is the path of the CDR Arrangement Revocation endpoint on the recipient base URI
// (services/datarecipient/design/arrangement-revocation.md, DR-1212).
const RevocationPath = "/arrangements/revoke"

const (
	formContentType  = "application/x-www-form-urlencoded"
	maxFormBytes     = 64 << 10
	arrangementJWT   = "cdr_arrangement_jwt"
	arrangementIDKey = "cdr_arrangement_id"
)

// NoticeJWTs verifies the JWTs of a notice. A JWT that is not valid gives ok false, and err is only for a failure of
// the data recipient, for example of the database.
type NoticeJWTs interface {
	// VerifyBearer gives the data holder brand ID of the iss.
	VerifyBearer(ctx context.Context, token string) (bankBrandID string, ok bool, err error)
	// VerifyArrangement gives the cdr_arrangement_id of a JWT of the same brand.
	VerifyArrangement(ctx context.Context, bankBrandID, token string) (arrangementID string, ok bool, err error)
}

type Notices interface {
	ReceiveNotice(ctx context.Context, bankBrandID, arrangementID string) error
}

type noticeOutcome string

const (
	noticeAccepted           noticeOutcome = "accepted"
	noticeUnauthenticated    noticeOutcome = "unauthenticated"
	noticeInvalidRequest     noticeOutcome = "invalid_request"
	noticeInvalidArrangement noticeOutcome = "invalid_arrangement"
)

// revocation ignores x-v and x-min-v, and its responses have no x-v (DR-1213).
func revocation(jwts NoticeJWTs, notices Notices) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			cds.WriteError(w, http.StatusMethodNotAllowed, cds.Expected,
				"The endpoint does not support the method "+r.Method+".")

			return
		}

		if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil ||
			mediaType != formContentType {
			outcome(r, noticeInvalidRequest)
			cds.WriteError(w, http.StatusUnsupportedMediaType, cds.Expected,
				"The Content-Type must be "+formContentType+".")

			return
		}

		bankBrandID, ok := authenticate(w, r, jwts)
		if !ok {
			return
		}

		arrangementID, ok := arrangement(w, r, jwts, bankBrandID)
		if !ok {
			return
		}

		err := notices.ReceiveNotice(r.Context(), bankBrandID, arrangementID)

		switch {
		case errors.Is(err, app.ErrInvalidArrangement):
			outcome(r, noticeInvalidArrangement)
			cds.WriteError(w, http.StatusUnprocessableEntity, cds.InvalidArrangement, arrangementID)
		case err != nil:
			failed(w, r, err)
		default:
			outcome(r, noticeAccepted)
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

// authenticate gives the brand ID of the bearer JWT, and sets it on the span (DR-1218 to DR-1226, DR-1235).
func authenticate(w http.ResponseWriter, r *http.Request, jwts NoticeJWTs) (string, bool) {
	scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		outcome(r, noticeUnauthenticated)
		w.Header().Set("WWW-Authenticate", "Bearer")
		w.WriteHeader(http.StatusUnauthorized)

		return "", false
	}

	bankBrandID, ok, err := jwts.VerifyBearer(r.Context(), token)
	if err != nil {
		failed(w, r, err)
		return "", false
	}

	if !ok {
		outcome(r, noticeUnauthenticated)
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		w.WriteHeader(http.StatusUnauthorized)

		return "", false
	}

	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.data_holder_brand.id", bankBrandID))

	return bankBrandID, true
}

// arrangement gives the cdr_arrangement_id of the form (DR-1227 to DR-1229).
func arrangement(w http.ResponseWriter, r *http.Request, jwts NoticeJWTs, bankBrandID string) (string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		invalidField(w, r, cds.FieldInvalid, arrangementJWT)
		return "", false
	}

	token := r.PostForm.Get(arrangementJWT)
	if token == "" {
		invalidField(w, r, cds.FieldMissing, arrangementJWT)
		return "", false
	}

	arrangementID, ok, err := jwts.VerifyArrangement(r.Context(), bankBrandID, token)
	if err != nil {
		failed(w, r, err)
		return "", false
	}

	if !ok {
		invalidField(w, r, cds.FieldInvalid, arrangementJWT)
		return "", false
	}

	if formID, present := r.PostForm[arrangementIDKey]; present && (len(formID) != 1 || formID[0] != arrangementID) {
		invalidField(w, r, cds.FieldInvalid, arrangementIDKey)
		return "", false
	}

	return arrangementID, true
}

func invalidField(w http.ResponseWriter, r *http.Request, e cds.Error, field string) {
	outcome(r, noticeInvalidRequest)
	cds.WriteError(w, http.StatusBadRequest, e, field)
}

// failed logs only the types of the error, because its text can contain a JWT ID or an arrangement ID (DR-1235).
func failed(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "the notice failed", "error.type", problem.ErrorTypes(err))
	cds.WriteError(w, http.StatusInternalServerError, cds.Unexpected, "The data recipient could not record the notice.")
}

func outcome(r *http.Request, value noticeOutcome) {
	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.notice.outcome", string(value)))
}
