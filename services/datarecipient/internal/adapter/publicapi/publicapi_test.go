package publicapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/publicapi"
)

const redirectURI = "https://localhost:8585/connect/callback"

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()

	mux := http.NewServeMux()
	publicapi.Register(mux, publicapi.Ports{
		JWKS:        func() any { return map[string]any{"keys": []map[string]string{{"kid": "key-1"}}} },
		RedirectURI: redirectURI,
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(
		rec,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "https://attacker.example"+path, nil),
	)

	return rec
}

// Verifies: DR-0709
func TestTheJWKSIsJSONWithNoCache(t *testing.T) {
	rec := get(t, "/jwks")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{"keys": [{"kid": "key-1"}]}`, rec.Body.String())
}

// Verifies: DR-0731
func TestTheSectorIdentifierDocumentHasOnlyTheRedirectURI(t *testing.T) {
	rec := get(t, "/sector-identifier.json")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `["`+redirectURI+`"]`, rec.Body.String())
}

// Verifies: DR-0707, DR-0708
func TestEachOtherPathGets404WithNoBodyAndNoCookie(t *testing.T) {
	for _, path := range []string{"/", "/index.html", "/jwks/", "/arrangements/revoke/", "/api/session"} {
		rec := get(t, path)

		assert.Equal(t, http.StatusNotFound, rec.Code, path)
		assert.Empty(t, rec.Body.String(), path)
		assert.Empty(t, rec.Header().Values("Set-Cookie"), path)
	}

	// The Host header of the request does not matter.
	assert.Equal(t, http.StatusOK, get(t, "/jwks").Code)
}
