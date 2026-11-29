package root

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
)

var ui = fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Web app</title>")}}

func testListeners(t *testing.T) (internal, web httpserver.Listener) {
	t.Helper()

	got := buildListeners(t, readyParticipant)

	return got[0], got[1]
}

var readyParticipant = participantPorts{
	JWKS:        func() any { return map[string]any{"keys": []any{}} },
	RedirectURI: "https://" + webAppHost + callbackPath,
	Ready:       func(context.Context) error { return nil },
}

// buildListeners gives the internal, the web app and the public listener of the settings of setServe.
func buildListeners(t *testing.T, p participantPorts) []httpserver.Listener {
	t.Helper()

	setServe(t)

	cfg, err := loadConfig()
	require.NoError(t, err)

	pool := databasetest.New(t)
	require.NoError(t, migrate(t.Context(), pool))

	cases, err := newUseCases(pool, cfg)
	require.NoError(t, err)

	got, err := listeners(pool, cfg, testCertificates(t, cfg), ui, cases, p)
	require.NoError(t, err)
	require.Len(t, got, 3)

	return got
}

func testCertificates(t *testing.T, cfg config) listenerCertificates {
	t.Helper()

	load := func(paths certificatePaths, name string) *cds.ServerCertificate {
		pair, err := tls.LoadX509KeyPair(paths.cert, paths.key)
		require.NoError(t, err)
		cert, err := cds.NewServerCertificate(t.Context(), name, pair)
		require.NoError(t, err)

		return cert
	}

	return listenerCertificates{
		webApp: load(cfg.webAppCert, "web app"),
		public: load(cfg.participant.publicCert, "public"),
	}
}

func send(t *testing.T, listener httpserver.Listener, host, path string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	listener.Handler.ServeHTTP(
		rec,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+host+path, nil),
	)

	return rec
}

// Verifies: DR-0014
func TestTheInternalListenerIsPlainHTTPAndServesTheHealthProbes(t *testing.T) {
	internal, _ := testListeners(t)

	assert.Equal(t, 8080, internal.Port)
	assert.Nil(t, internal.TLSConfig)

	// The kubelet sends the IP address of the pod as the Host of a probe.
	for _, path := range []string{"/livez", "/readyz"} {
		assert.Equal(t, http.StatusOK, send(t, internal, "10.1.2.3:8080", path).Code, path)
	}

	assert.Equal(
		t,
		http.StatusNotFound,
		send(t, internal, "10.1.2.3:8080", "/").Code,
		"the internal listener has no web app",
	)
}

// Verifies: DR-0203, DR-0204, DR-0205
func TestTheWebAppListenerHasTLSAndServesOnlyTheWebApp(t *testing.T) {
	_, web := testListeners(t)

	assert.Equal(t, 8085, web.Port)
	require.NotNil(t, web.TLSConfig)
	assert.Equal(t, tls.NoClientCert, web.TLSConfig.ClientAuth)
	assert.Equal(t, uint16(tls.VersionTLS12), web.TLSConfig.MinVersion)

	page := send(t, web, webAppHost, "/")
	require.Equal(t, http.StatusOK, page.Code)
	assert.Contains(t, page.Body.String(), "<title>Web app</title>")

	// The catch-all of the web app gives its HTML page, not a probe.
	assert.Contains(t, send(t, web, webAppHost, "/readyz").Body.String(), "<title>Web app</title>")
}

// Verifies: DR-0206
func TestTheWebAppRefusesAHostThatIsNotAllowed(t *testing.T) {
	_, web := testListeners(t)

	assert.Equal(t, http.StatusForbidden, send(t, web, "attacker.example:8585", "/").Code)
}

// Verifies: DR-0219, DR-0222
func TestTheWebAppServesTheStylesheetAndTheMarkOfTheBrand(t *testing.T) {
	_, web := testListeners(t)

	styles := send(t, web, webAppHost, "/brand/styles.css")
	require.Equal(t, http.StatusOK, styles.Code)
	assert.Equal(t, "text/css; charset=utf-8", styles.Header().Get("Content-Type"))
	assert.Contains(t, styles.Body.String(), "--ds-color-brand")

	mark := send(t, web, webAppHost, "/brand/mark.svg")
	require.Equal(t, http.StatusOK, mark.Code)
	assert.Equal(t, "image/svg+xml", mark.Header().Get("Content-Type"))
}

// Verifies: DR-0220, DR-1206
func TestTheWebAppGivesTheBrandOfTheInstance(t *testing.T) {
	_, web := testListeners(t)

	brand := send(t, web, webAppHost, "/api/brand")
	require.Equal(t, http.StatusOK, brand.Code)

	want := `{"brandName": "Fernleaf", "photos": [], "contactEmail": "cdr@fernleaf.test"}`
	assert.JSONEq(t, want, brand.Body.String())
}

// Verifies: DR-0637, DR-0704, DR-0705
func TestThePublicListenerHasTLSWithNoClientCertificateAndServesTheJWKS(t *testing.T) {
	public := buildListeners(t, readyParticipant)[2]

	assert.Equal(t, 8081, public.Port)
	require.NotNil(t, public.TLSConfig)
	assert.Equal(t, tls.NoClientCert, public.TLSConfig.ClientAuth)
	assert.Equal(t, http.StatusOK, send(t, public, "sorrel:8081", "/jwks").Code)
	assert.Equal(t, http.StatusNotFound, send(t, public, "sorrel:8081", "/").Code)
}

// Verifies: DR-0720
func TestTheDataRecipientIsNotReadyWithoutItsCopyOfTheRegister(t *testing.T) {
	notReady := readyParticipant
	notReady.Ready = func(context.Context) error { return errors.New("no copy of the Register") }

	internal := buildListeners(t, notReady)[0]

	assert.Equal(t, http.StatusServiceUnavailable, send(t, internal, "10.1.2.3:8080", "/readyz").Code)
	assert.Equal(t, http.StatusOK, send(t, internal, "10.1.2.3:8080", "/livez").Code)
}
