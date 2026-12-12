package webapp_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// fakeSignUps returns the configured error from each call, and records the arguments.
type fakeSignUps struct {
	signUpErr, verifyErr error
	address              string
	token, password      string
}

func (f *fakeSignUps) SignUp(_ context.Context, address string) error {
	f.address = address

	return f.signUpErr
}

func (f *fakeSignUps) Verify(_ context.Context, verification app.Verification) error {
	f.token, f.password = verification.Token, verification.Password

	return f.verifyErr
}

// post validates the response against the OpenAPI document, and returns the attributes of the request's span.
func post(t *testing.T, signUps *fakeSignUps, path, body string) (*httptest.ResponseRecorder, map[string]string) {
	t.Helper()

	mux := http.NewServeMux()
	require.NoError(t, webapp.Register(mux, ui, []string{host}, webapp.Ports{SignUps: signUps}))

	spans := tracetest.NewSpanRecorder()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)).Tracer("test")

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+host+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	ctx, span := tracer.Start(req.Context(), "request")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	span.End()

	resp := rec.Result()
	resp.Request = req
	require.NoError(t, loadSpec(t).ValidateResponse(resp))
	require.NoError(t, resp.Body.Close())

	attributes := map[string]string{}
	for _, attribute := range spans.Ended()[0].Attributes() {
		attributes[string(attribute.Key)] = attribute.Value.String()
	}

	return rec, attributes
}

// Verifies: DR-0307, DR-0503, DR-0003
func TestASignUpGives202WithNoBody(t *testing.T) {
	signUps := &fakeSignUps{}

	rec, span := post(t, signUps, "/api/sign-ups", `{"email": "name@example.test"}`)

	assert.Equal(t, http.StatusAccepted, rec.Code)
	assert.Empty(t, rec.Body.String())
	assert.Equal(t, "name@example.test", signUps.address)
	assert.Equal(t, "succeeded", span["app.outcome"])
}

// Verifies: DR-0209, DR-0344
func TestAnAddressThatIsNotValidGivesAFieldErrorAtTheEmail(t *testing.T) {
	_, err := domain.ParseEmailAddress("name")
	signUps := &fakeSignUps{signUpErr: err}

	rec, span := post(t, signUps, "/api/sign-ups", `{"email": "name"}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(),
		`"errors":[{"pointer":"#/email","detail":"Enter an email address in the format name@example.test"}]`)
	assert.Equal(t, "refused", span["app.outcome"])
}

// Verifies: DR-0502
func TestASignUpWhoseEmailIsNotSentGives503AndRecordsOnlyTheTypeOfTheError(t *testing.T) {
	signUps := &fakeSignUps{signUpErr: errors.Join(app.ErrMailNotSent, errors.New("550 name@example.test unknown"))}

	rec, span := post(t, signUps, "/api/sign-ups", `{"email": "name@example.test"}`)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	assert.Equal(t, "failed", span["app.outcome"])
	assert.NotContains(t, span["error.type"], "example.test")
	assert.Contains(t, span["error.type"], "*errors.errorString")
}

// Verifies: DR-0210, DR-0211
func TestTheAPIRefusesAnUnknownFieldASecondValueAndABodyLargerThan16KiB(t *testing.T) {
	for name, body := range map[string]string{
		"unknown field": `{"email": "name@example.test", "password": "x"}`,
		"second value":  `{"email": "name@example.test"} {}`,
	} {
		rec, _ := post(t, &fakeSignUps{}, "/api/sign-ups", body)

		assert.Equal(t, http.StatusBadRequest, rec.Code, name)
	}

	rec, _ := post(t, &fakeSignUps{}, "/api/sign-ups", `{"email": "`+strings.Repeat("a", 16<<10)+`"}`)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
}

// Verifies: DR-0334, DR-0336, DR-0003
func TestAVerificationGives204AndStartsNoSession(t *testing.T) {
	signUps := &fakeSignUps{}

	rec, span := post(t, signUps, "/api/sign-ups/verification", `{"token": "abc", "password": "a long password"}`)

	assert.Equal(t, http.StatusNoContent, rec.Code)
	assert.Empty(t, rec.Header().Values("Set-Cookie"))
	assert.Equal(t, "abc", signUps.token)
	assert.Equal(t, "a long password", signUps.password)
	assert.Equal(t, "succeeded", span["app.outcome"])
}

// Verifies: DR-0337
func TestALinkThatDoesNotWorkGives410(t *testing.T) {
	rec, span := post(t, &fakeSignUps{verifyErr: app.ErrLinkNotValid}, "/api/sign-ups/verification",
		`{"token": "abc", "password": "a long password"}`)

	assert.Equal(t, http.StatusGone, rec.Code)
	assert.Contains(t, rec.Body.String(), "This link does not work.")
	assert.Equal(t, "link_not_valid", span["app.outcome"])
}

// Verifies: DR-0317
func TestARefusedPasswordGivesAFieldErrorThatSaysWhy(t *testing.T) {
	_, err := domain.CheckPassword(strings.Repeat("a", 15), domain.PasswordContext{BrandName: "Sorrel"})

	rec, _ := post(t, &fakeSignUps{verifyErr: err}, "/api/sign-ups/verification",
		`{"token": "abc", "password": "aaaaaaaaaaaaaaa"}`)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(),
		`{"pointer":"#/password","detail":"This password repeats one character. Choose a different password"}`)
}
