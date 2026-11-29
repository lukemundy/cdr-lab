package webapp_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	brandID    = "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6"
	cookieName = "__Host-member-session-" + brandID
	memberID   = int64(42)
	// The type of the 403 for a session cookie with no valid session.
	sessionEndedType = "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0010"
)

// fakeSignIns signs in each address with the password "correct", as the member memberID.
type fakeSignIns struct {
	err      error
	address  string
	password string
}

func (f *fakeSignIns) SignIn(_ context.Context, address, password string) (int64, error) {
	f.address, f.password = address, password

	if f.err != nil {
		return 0, f.err
	}

	if password != "correct" {
		return 0, app.ErrNotSignedIn
	}

	return memberID, nil
}

type fakeResets struct {
	requestErr, resetErr error
	address              string
	verification         app.Verification
}

func (f *fakeResets) Request(_ context.Context, address string) error {
	f.address = address

	return f.requestErr
}

func (f *fakeResets) Reset(_ context.Context, verification app.Verification) error {
	f.verification = verification

	return f.resetErr
}

type site struct {
	ports webapp.Ports
	store *websession.Store[int64]
}

func newSite(signIns *fakeSignIns, resets *fakeResets) site {
	store := websession.NewStore[int64](10, 24*time.Hour, time.Now)

	return site{store: store, ports: webapp.Ports{SignIns: signIns, Resets: resets, Sessions: store, BrandID: brandID}}
}

type result struct {
	rec  *httptest.ResponseRecorder
	span map[string]string
}

// do validates the response against the OpenAPI document, and gives the attributes of the span of the request.
// browserAgent is the User-Agent of each request of a test.
const browserAgent = "Mozilla/5.0 (X11; Linux x86_64) Firefox/146.0"

func (s site) do(t *testing.T, method, path, body string, cookies ...*http.Cookie) result {
	t.Helper()

	mux := http.NewServeMux()
	require.NoError(t, webapp.Register(mux, ui, []string{host}, s.ports))

	spans := tracetest.NewSpanRecorder()
	tracer := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)).Tracer("test")

	req := httptest.NewRequestWithContext(t.Context(), method, "https://"+host+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", browserAgent)
	req.Header.Set("Accept-Language", "en-AU")

	for _, c := range cookies {
		req.AddCookie(c)
	}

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

	return result{rec: rec, span: attributes}
}

func (s site) signIn(t *testing.T, password string, cookies ...*http.Cookie) result {
	t.Helper()

	return s.do(t, http.MethodPost, "/api/session", `{"email": "name@example.test", "password": "`+password+`"}`,
		cookies...)
}

func (s site) readSession(t *testing.T, cookies ...*http.Cookie) result {
	t.Helper()

	return s.do(t, http.MethodGet, "/api/session", "", cookies...)
}

func sessionCookie(t *testing.T, r result) *http.Cookie {
	t.Helper()

	cookies := r.rec.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, cookieName, cookies[0].Name)

	return cookies[0]
}

func assertExpired(t *testing.T, r result) {
	t.Helper()

	cookie := sessionCookie(t, r)
	assert.Empty(t, cookie.Value)
	assert.Contains(t, r.rec.Header().Get("Set-Cookie"), "Max-Age=0")
}

// Verifies: DR-0404, DR-0003, DR-0430, DR-0431, SESS-0009
func TestASignInStartsASessionWithTheCookieOfTheBrand(t *testing.T) {
	signIns := &fakeSignIns{}
	s := newSite(signIns, nil)

	r := s.signIn(t, "correct")

	require.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Equal(t, "name@example.test", signIns.address)
	cookie := sessionCookie(t, r)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.True(t, cookie.Secure)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, "succeeded", r.span["app.outcome"])

	subject, ok := s.store.Subject(cookie.Value)
	require.True(t, ok)
	assert.Equal(t, memberID, subject)
	assert.Equal(t, http.StatusNoContent, s.readSession(t, cookie).rec.Code)
}

// Verifies: DR-0405, DR-0406, DR-0003
func TestAnUnknownAddressAndAnIncorrectPasswordGiveTheSameRefusal(t *testing.T) {
	s := newSite(&fakeSignIns{}, nil)

	r := s.signIn(t, "incorrect")

	require.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.JSONEq(t, `{"type": "about:blank", "title": "Bad Request", "status": 400, "detail": "We could not sign `+
		`you in. Check your email address and password. If you signed up, confirm your email address first."}`,
		r.rec.Body.String())
	assert.Empty(t, r.rec.Header().Values("Set-Cookie"))
	assert.Equal(t, "refused", r.span["app.outcome"])
}

// Verifies: DR-0422, SESS-0003
func TestASignInEndsTheSessionOfTheRequestAndAFailedSignInKeepsIt(t *testing.T) {
	s := newSite(&fakeSignIns{}, nil)
	first := sessionCookie(t, s.signIn(t, "correct"))

	s.signIn(t, "incorrect", first)
	assert.Equal(t, http.StatusNoContent, s.readSession(t, first).rec.Code, "a failed sign-in keeps the session")

	second := sessionCookie(t, s.signIn(t, "correct", first))

	assert.NotEqual(t, first.Value, second.Value)
	assert.Equal(t, http.StatusForbidden, s.readSession(t, first).rec.Code)
	assert.Equal(t, http.StatusNoContent, s.readSession(t, second).rec.Code)
}

// Verifies: DR-0426
func TestAFullStoreRefusesASignInWith503(t *testing.T) {
	signIns := &fakeSignIns{}
	s := newSite(signIns, nil)
	s.store = websession.NewStore[int64](1, 24*time.Hour, time.Now)
	s.ports.Sessions = s.store
	current := sessionCookie(t, s.signIn(t, "correct"))

	r := s.signIn(t, "correct")

	assert.Equal(t, http.StatusServiceUnavailable, r.rec.Code)
	assert.Equal(t, "failed", r.span["app.outcome"])

	assert.Equal(t, http.StatusNoContent, s.signIn(t, "correct", current).rec.Code,
		"the session of the request gives its place")
}

func TestASignInThatFailsForADifferentReasonGives500(t *testing.T) {
	s := newSite(&fakeSignIns{err: errors.New("the database is down")}, nil)

	r := s.signIn(t, "correct")

	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
	assert.Equal(t, "failed", r.span["app.outcome"])
}

// Verifies: DR-0412
func TestWithNoSessionCookieTheSessionIsForbidden(t *testing.T) {
	r := newSite(&fakeSignIns{}, nil).readSession(t)

	require.Equal(t, http.StatusForbidden, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"type":"about:blank"`)
	assert.Empty(t, r.rec.Header().Values("Set-Cookie"))
}

// Verifies: DR-0413
func TestASessionCookieWithNoValidSessionSaysThatTheSessionEndedAndExpiresTheCookie(t *testing.T) {
	r := newSite(&fakeSignIns{}, nil).readSession(t, &http.Cookie{
		Name: cookieName, Value: "not-a-session", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})

	require.Equal(t, http.StatusForbidden, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"type":"`+sessionEndedType+`"`)
	assertExpired(t, r)
}

// Verifies: DR-0410, DR-0433, SESS-0011
func TestASignOutEndsTheSessionAndExpiresTheCookie(t *testing.T) {
	s := newSite(&fakeSignIns{}, nil)
	cookie := sessionCookie(t, s.signIn(t, "correct"))

	r := s.do(t, http.MethodDelete, "/api/session", "", cookie)

	require.Equal(t, http.StatusNoContent, r.rec.Code)
	assertExpired(t, r)
	assert.Empty(t, r.rec.Header().Get("Clear-Site-Data"))
	assert.Equal(t, http.StatusForbidden, s.readSession(t, cookie).rec.Code)
}

// Verifies: DR-0448, SESS-0012
func TestEndAllOfTheStoreEndsEachSessionOfTheMember(t *testing.T) {
	s := newSite(&fakeSignIns{}, nil)
	first, second := sessionCookie(t, s.signIn(t, "correct")), sessionCookie(t, s.signIn(t, "correct"))

	s.store.EndAllOf(memberID)

	assert.Equal(t, http.StatusForbidden, s.readSession(t, first).rec.Code)
	assert.Equal(t, http.StatusForbidden, s.readSession(t, second).rec.Code)
}

// Verifies: DR-0441, DR-0503, DR-0003
func TestAResetRequestGives202ForEachAddress(t *testing.T) {
	resets := &fakeResets{}

	r := newSite(nil, resets).do(t, http.MethodPost, "/api/password-resets", `{"email": "name@example.test"}`)

	assert.Equal(t, http.StatusAccepted, r.rec.Code)
	assert.Empty(t, r.rec.Body.String())
	assert.Equal(t, "name@example.test", resets.address)
	assert.Equal(t, "succeeded", r.span["app.outcome"])
}

// Verifies: DR-0514
func TestAResetRequestWhoseEmailFailsGivesTheSameResponseAndRecordsTheFailure(t *testing.T) {
	resets := &fakeResets{requestErr: errors.Join(app.ErrMailNotSent, errors.New("550 name@example.test unknown"))}

	r := newSite(nil, resets).do(t, http.MethodPost, "/api/password-resets", `{"email": "name@example.test"}`)

	assert.Equal(t, http.StatusAccepted, r.rec.Code)
	assert.Empty(t, r.rec.Body.String())
	assert.Equal(t, "succeeded", r.span["app.outcome"])
	assert.Contains(t, r.span["error.type"], "*errors.errorString")
	assert.NotContains(t, r.span["error.type"], "example.test")
}

// Verifies: DR-0209
func TestAResetRequestWithAnAddressThatIsNotValidGivesAFieldError(t *testing.T) {
	_, err := domain.ParseEmailAddress("name")

	r := newSite(nil, &fakeResets{requestErr: err}).do(t, http.MethodPost, "/api/password-resets",
		`{"email": "name"}`)

	assert.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"pointer":"#/email"`)
	assert.Equal(t, "refused", r.span["app.outcome"])
}

// Verifies: DR-0448, DR-0003
func TestAResetGives204AndStartsNoSession(t *testing.T) {
	resets := &fakeResets{}

	r := newSite(nil, resets).do(t, http.MethodPost, "/api/password-resets/confirmation",
		`{"token": "abc", "password": "a long password"}`)

	assert.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Empty(t, r.rec.Header().Values("Set-Cookie"))
	assert.Equal(t, app.Verification{Token: "abc", Password: "a long password"}, resets.verification)
	assert.Equal(t, "succeeded", r.span["app.outcome"])
}

// Verifies: DR-0514
func TestAResetWhoseEmailFailsGives204AndRecordsTheFailure(t *testing.T) {
	resets := &fakeResets{resetErr: errors.Join(app.ErrMailNotSent, errors.New("550 unknown"))}

	r := newSite(nil, resets).do(t, http.MethodPost, "/api/password-resets/confirmation",
		`{"token": "abc", "password": "a long password"}`)

	assert.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Equal(t, "succeeded", r.span["app.outcome"])
	assert.NotEmpty(t, r.span["error.type"])
}

// Verifies: DR-0449
func TestAResetLinkThatDoesNotWorkGives410AndSaysToAskForANewLink(t *testing.T) {
	r := newSite(nil, &fakeResets{resetErr: app.ErrLinkNotValid}).do(t, http.MethodPost,
		"/api/password-resets/confirmation", `{"token": "abc", "password": "a long password"}`)

	assert.Equal(t, http.StatusGone, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), "This link does not work.")
	assert.Contains(t, r.rec.Body.String(), "Ask for a new link.")
	assert.Equal(t, "link_not_valid", r.span["app.outcome"])
}

// Verifies: DR-0446
func TestAResetWithAPasswordThatBreaksTheRulesGivesAFieldError(t *testing.T) {
	_, err := domain.CheckPassword("short", domain.PasswordContext{BrandName: "Sorrel"})

	r := newSite(nil, &fakeResets{resetErr: err}).do(t, http.MethodPost, "/api/password-resets/confirmation",
		`{"token": "abc", "password": "short"}`)

	assert.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"pointer":"#/password"`)
}

// Verifies: DR-0411
func TestTheSignInAndTheResetAreNotGETRequests(t *testing.T) {
	s := newSite(&fakeSignIns{}, &fakeResets{})

	for _, path := range []string{"/api/password-resets", "/api/password-resets/confirmation"} {
		_, rec := send(t, s.ports, http.MethodGet, path)

		assert.GreaterOrEqual(t, rec.Code, http.StatusBadRequest, path)
	}
}

// Verifies: DR-0423, DR-0425
func TestTheStoreKeeps10000SessionsAndEachEnds24HoursAfterItsStart(t *testing.T) {
	assert.Equal(t, 10_000, webapp.MaxSessions)

	clock := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	s := newSite(&fakeSignIns{}, nil)
	s.store = websession.NewStore[int64](webapp.MaxSessions, webapp.SessionLifetime, func() time.Time { return clock })
	s.ports.Sessions = s.store
	cookie := sessionCookie(t, s.signIn(t, "correct"))

	clock = clock.Add(24*time.Hour - time.Second)

	assert.Equal(t, http.StatusNoContent, s.readSession(t, cookie).rec.Code)

	clock = clock.Add(time.Second)

	assert.Equal(t, http.StatusForbidden, s.readSession(t, cookie).rec.Code)
}
