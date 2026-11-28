package websession_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
)

const name = "member-session-brand-1"

func newSessions(sameSite http.SameSite) websession.Sessions[int64] {
	store := websession.NewStore[int64](10, time.Hour, time.Now)

	return websession.New(store, name, sameSite)
}

func requestWith(t *testing.T, cookies ...*http.Cookie) *http.Request {
	t.Helper()

	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	for _, c := range cookies {
		r.AddCookie(c)
	}

	return r
}

func startCookie(t *testing.T, s websession.Sessions[int64], subject int64, cookies ...*http.Cookie) *http.Cookie {
	t.Helper()

	place, err := s.Reserve(requestWith(t, cookies...))
	require.NoError(t, err)

	w := httptest.NewRecorder()
	s.Start(w, place, subject)

	result := w.Result().Cookies()
	require.Len(t, result, 1)

	return result[0]
}

// Verifies: SESS-0001, SESS-0009, SESS-0010
func TestTheCookieHasOnlyTheSessionIDWithTheHostPrefixAndNoExpiry(t *testing.T) {
	for _, sameSite := range []http.SameSite{http.SameSiteStrictMode, http.SameSiteLaxMode} {
		cookie := startCookie(t, newSessions(sameSite), 42)

		assert.Equal(t, "__Host-"+name, cookie.Name)
		assert.True(t, cookie.Secure)
		assert.True(t, cookie.HttpOnly)
		assert.Equal(t, sameSite, cookie.SameSite)
		assert.Equal(t, "/", cookie.Path)
		assert.Empty(t, cookie.Domain)
		assert.Zero(t, cookie.MaxAge)
		assert.True(t, cookie.Expires.IsZero())
	}
}

// Verifies: SESS-0003
func TestAStartEndsTheSessionOfTheCookieOfTheRequest(t *testing.T) {
	s := newSessions(http.SameSiteLaxMode)
	first := startCookie(t, s, 42)

	second := startCookie(t, s, 42, first)

	assert.NotEqual(t, first.Value, second.Value)
	_, ok := s.SubjectOf(requestWith(t, first))
	assert.False(t, ok)

	subject, ok := s.SubjectOf(requestWith(t, second))
	assert.True(t, ok)
	assert.Equal(t, int64(42), subject)
}

func TestAReleaseKeepsTheSessionOfTheCookieOfTheRequest(t *testing.T) {
	s := newSessions(http.SameSiteLaxMode)
	cookie := startCookie(t, s, 42)

	place, err := s.Reserve(requestWith(t, cookie))
	require.NoError(t, err)
	place.Release()

	_, ok := s.SubjectOf(requestWith(t, cookie))
	assert.True(t, ok)
}

// Verifies: SESS-0007, SESS-0011
func TestEndOfEndsTheSessionAndExpireSetsMaxAge0(t *testing.T) {
	s := newSessions(http.SameSiteLaxMode)
	cookie := startCookie(t, s, 42)

	s.EndOf(requestWith(t, cookie))

	w := httptest.NewRecorder()
	s.Expire(w)

	_, ok := s.SubjectOf(requestWith(t, cookie))
	assert.False(t, ok)
	assert.True(t, s.HasCookie(requestWith(t, cookie)))
	assert.Contains(t, w.Header().Get("Set-Cookie"), "Max-Age=0")
	assert.Contains(t, w.Header().Get("Set-Cookie"), "__Host-"+name+"=;")
}

func TestARequestWithADifferentCookieHasNoSession(t *testing.T) {
	s := newSessions(http.SameSiteLaxMode)
	cookie := startCookie(t, s, 42)
	other := &http.Cookie{
		Name: "__Host-member-session-brand-2", Value: cookie.Value, Secure: true, HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}

	assert.False(t, s.HasCookie(requestWith(t, other)))
	_, ok := s.SubjectOf(requestWith(t, other))
	assert.False(t, ok)
}

// Verifies: SESS-0013
func TestValidNameRefusesAValueThatACookieNameCannotContain(t *testing.T) {
	assert.True(t, websession.ValidName("d7385786-d8b1-4d4b-bb80-b21616df1a4d"))

	for _, value := range []string{"", "a b", "a;b", "a=b", "a,b", "a\"b", "é"} {
		assert.False(t, websession.ValidName(value), "value %q", value)
	}
}

func TestSessionOfGivesTheSubjectAndTheIDOfAValidSessionOnly(t *testing.T) {
	s := newSessions(http.SameSiteLaxMode)
	cookie := startCookie(t, s, 42)

	subject, id, ok := s.SessionOf(requestWith(t, cookie))
	require.True(t, ok)
	assert.Equal(t, int64(42), subject)
	assert.Equal(t, cookie.Value, id)

	_, _, ok = s.SessionOf(requestWith(t, &http.Cookie{
		Name: cookie.Name, Value: "not-a-session", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}))
	assert.False(t, ok)

	_, _, ok = s.SessionOf(requestWith(t))
	assert.False(t, ok)
}
