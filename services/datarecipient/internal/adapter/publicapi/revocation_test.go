package publicapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/publicapi"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

//nolint:gosec // G101 reads the invented JWT values as credentials
const (
	bank         = "wattle"
	bearerJWT    = "bearer.jwt.value"
	noticeJWT    = "arrangement.jwt.value"
	arrangement1 = "arrangement-1"
)

// fakeJWTs accepts bearerJWT as a JWT from bank, and noticeJWT as a JWT from bank for arrangement1.
type fakeJWTs struct{ err error }

func (f fakeJWTs) VerifyBearer(_ context.Context, token string) (string, bool, error) {
	return bank, token == bearerJWT, f.err
}

func (f fakeJWTs) VerifyArrangement(_ context.Context, bankBrandID, token string) (string, bool, error) {
	return arrangement1, bankBrandID == bank && token == noticeJWT, f.err
}

type fakeNotices struct {
	err      error
	received []string
}

func (f *fakeNotices) ReceiveNotice(_ context.Context, bankBrandID, arrangementID string) error {
	f.received = append(f.received, bankBrandID+"/"+arrangementID)

	return f.err
}

type noticeRequest struct {
	method, contentType, authorization string
	form                               url.Values
}

func validNotice() noticeRequest {
	return noticeRequest{
		method: http.MethodPost, contentType: "application/x-www-form-urlencoded",
		authorization: "Bearer " + bearerJWT, form: url.Values{"cdr_arrangement_jwt": {noticeJWT}},
	}
}

func send(
	t *testing.T, req noticeRequest, jwts fakeJWTs, notices *fakeNotices,
) (*httptest.ResponseRecorder, sdktrace.ReadOnlySpan) {
	t.Helper()

	mux := http.NewServeMux()
	publicapi.Register(mux, publicapi.Ports{NoticeJWTs: jwts, Notices: notices})

	spans := tracetest.NewSpanRecorder()
	ctx, span := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)).Tracer("test").Start(t.Context(), "req")

	r := httptest.NewRequestWithContext(ctx, req.method, "https://sorrel:8581/arrangements/revoke",
		strings.NewReader(req.form.Encode()))
	r.Header.Set("Content-Type", req.contentType)
	r.Header.Set("x-v", "99")

	if req.authorization != "" {
		r.Header.Set("Authorization", req.authorization)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	span.End()

	return rec, spans.Ended()[0]
}

func attributes(span sdktrace.ReadOnlySpan) map[attribute.Key]string {
	values := map[attribute.Key]string{}
	for _, a := range span.Attributes() {
		values[a.Key] = a.Value.String()
	}

	return values
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) (string, string) {
	t.Helper()

	var body struct {
		Errors []struct {
			Code   string `json:"code"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Errors, 1)

	return body.Errors[0].Code, body.Errors[0].Detail
}

// Verifies: DR-1212, DR-1213, DR-1232, DR-1235
func TestAValidNoticeGets204WithNoBodyAndNoVersion(t *testing.T) {
	notices := &fakeNotices{}

	rec, span := send(t, validNotice(), fakeJWTs{}, notices)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Empty(t, rec.Header().Get("x-v"))
	assert.Equal(t, []string{bank + "/" + arrangement1}, notices.received)
	assert.Equal(t, map[attribute.Key]string{
		"app.notice.outcome": "accepted", "app.data_holder_brand.id": bank,
	}, attributes(span))
}

// Verifies: DR-1229
func TestAFormArrangementIDThatIsEqualToTheJWTIsAccepted(t *testing.T) {
	req := validNotice()
	req.form.Set("cdr_arrangement_id", arrangement1)

	rec, _ := send(t, req, fakeJWTs{}, &fakeNotices{})

	assert.Equal(t, http.StatusNoContent, rec.Code)
}

// Verifies: DR-1214, DR-1216
func TestADifferentMethodGets405WithAllowPost(t *testing.T) {
	req := validNotice()
	req.method = http.MethodGet

	rec, _ := send(t, req, fakeJWTs{}, &fakeNotices{})

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Equal(t, http.MethodPost, rec.Header().Get("Allow"))
	code, _ := errorCode(t, rec)
	assert.Equal(t, "urn:au-cds:error:cds-all:GeneralError/Expected", code)
}

// Verifies: DR-1215, DR-1216
func TestABodyThatIsNotAFormGets415(t *testing.T) {
	req := validNotice()
	req.contentType = "application/json"

	rec, _ := send(t, req, fakeJWTs{}, &fakeNotices{})

	assert.Equal(t, http.StatusUnsupportedMediaType, rec.Code)
	code, _ := errorCode(t, rec)
	assert.Equal(t, "urn:au-cds:error:cds-all:GeneralError/Expected", code)
}

// Verifies: DR-1218, DR-1219, DR-1216, DR-1235
func TestANoticeWithNoValidBearerJWTGets401WithNoBody(t *testing.T) {
	for name, tc := range map[string]struct{ authorization, challenge string }{
		"no header":          {"", "Bearer"},
		"a different scheme": {"Basic " + bearerJWT, "Bearer"},
		"a JWT not valid":    {"Bearer other.jwt.value", `Bearer error="invalid_token"`},
	} {
		t.Run(name, func(t *testing.T) {
			req := validNotice()
			req.authorization = tc.authorization
			notices := &fakeNotices{}

			rec, span := send(t, req, fakeJWTs{}, notices)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Equal(t, tc.challenge, rec.Header().Get("WWW-Authenticate"))
			assert.Empty(t, rec.Body.String())
			assert.Empty(t, notices.received)
			assert.Equal(t, map[attribute.Key]string{"app.notice.outcome": "unauthenticated"}, attributes(span))
		})
	}
}

// Verifies: DR-1227, DR-1228, DR-1229, DR-1216
func TestANoticeWithNoValidArrangementJWTGets400(t *testing.T) {
	for name, tc := range map[string]struct {
		form         url.Values
		code, detail string
	}{
		"only cdr_arrangement_id": {
			url.Values{"cdr_arrangement_id": {arrangement1}},
			"urn:au-cds:error:cds-all:Field/Missing",
			"cdr_arrangement_jwt",
		},
		"a JWT not valid": {
			url.Values{"cdr_arrangement_jwt": {"other.jwt.value"}},
			"urn:au-cds:error:cds-all:Field/Invalid",
			"cdr_arrangement_jwt",
		},
		"a different cdr_arrangement_id": {
			url.Values{"cdr_arrangement_jwt": {noticeJWT}, "cdr_arrangement_id": {"arrangement-2"}},
			"urn:au-cds:error:cds-all:Field/Invalid", "cdr_arrangement_id",
		},
	} {
		t.Run(name, func(t *testing.T) {
			req := validNotice()
			req.form = tc.form
			notices := &fakeNotices{}

			rec, span := send(t, req, fakeJWTs{}, notices)

			assert.Equal(t, http.StatusBadRequest, rec.Code)
			code, detail := errorCode(t, rec)
			assert.Equal(t, tc.code, code)
			assert.Equal(t, tc.detail, detail)
			assert.Empty(t, notices.received)
			assert.Equal(t, "invalid_request", attributes(span)["app.notice.outcome"])
		})
	}
}

// Verifies: DR-1231, DR-1216, DR-1235
func TestANoticeForAnArrangementThatTheBankCannotEndGets422(t *testing.T) {
	rec, span := send(t, validNotice(), fakeJWTs{}, &fakeNotices{err: app.ErrInvalidArrangement})

	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	code, detail := errorCode(t, rec)
	assert.Equal(t, "urn:au-cds:error:cds-all:Authorisation/InvalidArrangement", code)
	assert.Equal(t, arrangement1, detail)
	assert.Equal(t, map[attribute.Key]string{
		"app.notice.outcome": "invalid_arrangement", "app.data_holder_brand.id": bank,
	}, attributes(span))
}

func TestAFailureOfTheDataRecipientGets500(t *testing.T) {
	rec, _ := send(t, validNotice(), fakeJWTs{err: errors.New("the database is not available")}, &fakeNotices{})

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
