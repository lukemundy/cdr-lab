package cdrclient_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/require"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

const (
	softwareProductID = "6b1f1a54-2f37-4d7b-9a43-3f1d2b7c9e10"
	recipientBrandID  = "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6"
	registerToken     = "register-access-token"
	ssaValue          = "header.ssa-claims.signature"
	clientID          = "a1c2e3f4-registered-client"
	requestURI        = "urn:ietf:params:oauth:request_uri:a8f3c1d2e4b5"
)

type testCA struct {
	cert *x509.Certificate
	key  *rsa.PrivateKey
}

func newTestCA(t *testing.T, name string) testCA {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	cert, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	return testCA{cert: cert, key: key}
}

func (ca testCA) pool() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(ca.cert)

	return pool
}

func (ca testCA) issue(t *testing.T, usage x509.ExtKeyUsage) tls.Certificate {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "leaf"},
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, DNSNames: []string{"localhost"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	require.NoError(t, err)

	leaf, err := x509.ParseCertificate(der)
	require.NoError(t, err)

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}
}

// staticCertificate is a CertificateSource that a test can change.
type staticCertificate struct {
	mu   sync.Mutex
	cert tls.Certificate
}

func (s *staticCertificate) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cert := s.cert

	return &cert, nil
}

func (s *staticCertificate) set(cert tls.Certificate) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.cert = cert
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = c.now.Add(d)
}

type request struct {
	method, path, query string
	header              http.Header
	body                []byte
	clientCertificates  []*x509.Certificate
}

// participants is a fake Register and a fake data holder: a TLS server for the public endpoints, and an mTLS server
// for the secure endpoints.
type participants struct {
	t              *testing.T
	publicCA       testCA
	cdrCA          testCA
	public, secure *httptest.Server
	clientCert     *staticCertificate
	keys           []authserver.SigningKey
	// bankKeys sign the authorisation responses and the ID tokens of the bank.
	bankKeys []authserver.SigningKey
	clock    *clock
	spans    *tracetest.SpanRecorder

	mu       sync.Mutex
	requests []request
	handlers map[string]http.HandlerFunc
}

func newParticipants(t *testing.T) *participants {
	t.Helper()

	p := &participants{
		t: t, publicCA: newTestCA(t, "Test public CA"), cdrCA: newTestCA(t, "Test CDR CA"),
		clock: &clock{now: time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)}, spans: tracetest.NewSpanRecorder(),
	}

	key, err := authserver.NewSigningKey()
	require.NoError(t, err)

	p.keys = []authserver.SigningKey{key}

	bankKey, err := authserver.NewSigningKey()
	require.NoError(t, err)

	p.bankKeys = []authserver.SigningKey{bankKey}
	p.clientCert = &staticCertificate{cert: p.cdrCA.issue(t, x509.ExtKeyUsageClientAuth)}

	p.public = httptest.NewUnstartedServer(http.HandlerFunc(p.serve))
	p.public.TLS = &tls.Config{
		Certificates: []tls.Certificate{p.publicCA.issue(t, x509.ExtKeyUsageServerAuth)},
		ClientAuth:   tls.RequestClientCert,
		MinVersion:   tls.VersionTLS12,
	}
	p.public.StartTLS()
	t.Cleanup(p.public.Close)

	p.secure = httptest.NewUnstartedServer(http.HandlerFunc(p.serve))
	p.secure.TLS = &tls.Config{
		Certificates: []tls.Certificate{p.cdrCA.issue(t, x509.ExtKeyUsageServerAuth)},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    p.cdrCA.pool(),
		MinVersion:   tls.VersionTLS12,
	}
	p.secure.StartTLS()
	t.Cleanup(p.secure.Close)

	p.handlers = p.defaultHandlers()

	return p
}

func (p *participants) registerIssuer() string { return p.public.URL + "/idp" }
func (p *participants) bankIssuer() string     { return p.public.URL + "/bank" }

func (p *participants) defaultHandlers() map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"GET /idp/.well-known/openid-configuration": jsonHandler(http.StatusOK, map[string]any{
			"issuer": p.registerIssuer(), "token_endpoint": p.secure.URL + "/idp/connect/token",
		}),
		"POST /idp/connect/token": jsonHandler(http.StatusOK, map[string]any{
			"access_token": registerToken, "token_type": "Bearer", "expires_in": 300,
		}),
		"GET /cdr-register/v1/all/data-recipients/brands/" + recipientBrandID + "/software-products/" +
			softwareProductID + "/ssa": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/jwt")
			_, _ = io.WriteString(w, ssaValue)
		},
		"GET /cdr-register/v1/all/data-holders/brands": jsonHandler(http.StatusOK, map[string]any{
			"data": []map[string]any{{
				"dataHolderBrandId": "d7385786-d8b1-4d4b-bb80-b21616df1a4d", "brandName": "Wattle Bank",
				"industries": []string{"banking"}, "status": "ACTIVE",
				"endpointDetail": map[string]any{"infosecBaseUri": p.bankIssuer()},
			}},
			"links": map[string]any{},
		}),
		//nolint:gosec // G101 reads the field accreditationNumber as a credential
		"GET /cdr-register/v1/all/data-recipients": jsonHandler(http.StatusOK, map[string]any{
			"data": []map[string]any{{
				"legalEntityId": "5b0f3a4c-1d2e-4f60-8a9b-0c1d2e3f4a5b", "accreditationNumber": "ADR-SRL-0001",
				"dataRecipientBrands": []map[string]any{{"dataRecipientBrandId": recipientBrandID}},
			}},
		}),
		"GET /bank/.well-known/openid-configuration": jsonHandler(http.StatusOK, map[string]any{
			"issuer": p.bankIssuer(), "registration_endpoint": p.secure.URL + "/register",
			"jwks_uri": p.public.URL + "/bank/jwks", "authorization_endpoint": p.public.URL + "/bank/authorize",
			"pushed_authorization_request_endpoint": p.secure.URL + "/par", "token_endpoint": p.secure.URL + "/token",
			"cdr_arrangement_revocation_endpoint": p.secure.URL + revocationPath,
		}),
		"POST /register": jsonHandler(http.StatusCreated, map[string]any{"client_id": clientID}),
		"GET /bank/jwks": func(w http.ResponseWriter, r *http.Request) {
			jsonHandler(http.StatusOK, authserver.PublicJWKS(p.currentBankKeys()))(w, r)
		},
		"POST /par": jsonHandler(http.StatusCreated, map[string]any{"request_uri": requestURI, "expires_in": 90}),
		"POST /token": func(w http.ResponseWriter, r *http.Request) {
			jsonHandler(http.StatusOK, p.tokenResponse(nil))(w, r)
		},
		"POST " + revocationPath: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	}
}

func jsonHandler(status int, body any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

func (p *participants) handle(pattern string, h http.HandlerFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.handlers[pattern] = h
}

func (p *participants) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)

	p.mu.Lock()
	p.requests = append(p.requests, request{
		method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, header: r.Header.Clone(), body: body,
		clientCertificates: r.TLS.PeerCertificates,
	})
	h, ok := p.handlers[r.Method+" "+r.URL.Path]
	p.mu.Unlock()

	if !ok {
		http.NotFound(w, r)
		return
	}

	h(w, r)
}

func (p *participants) received(method, path string) []request {
	p.mu.Lock()
	defer p.mu.Unlock()

	var found []request

	for _, r := range p.requests {
		if r.method == method && r.path == path {
			found = append(found, r)
		}
	}

	return found
}

func (p *participants) config() cdrclient.Config {
	return cdrclient.Config{
		SoftwareProductID:     softwareProductID,
		DataRecipientBrandID:  recipientBrandID,
		RegisterPublicBaseURI: p.public.URL,
		RegisterSecureBaseURI: p.secure.URL,
		SigningKeys:           p.keys,
		ClientCertificate:     p.clientCert,
		CDRCAs:                p.cdrCA.pool(),
		PublicRoots:           p.publicCA.pool(),
	}
}

func (p *participants) client() *cdrclient.Client {
	p.t.Helper()

	return p.clientWith(p.config())
}

func (p *participants) clientWith(cfg cdrclient.Config) *cdrclient.Client {
	p.t.Helper()

	c, err := cdrclient.NewWithTelemetryAndClock(cfg, sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(p.spans)),
		p.clock.Now)
	require.NoError(p.t, err)

	return c
}

// claims verifies the signature of a JWT with the public key of the first signing key, and gives its claims.
func (p *participants) claims(token string) (map[string]any, jose.Header) {
	p.t.Helper()

	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.PS256})
	require.NoError(p.t, err)

	var claims map[string]any
	require.NoError(p.t, parsed.Claims(&p.keys[0].Key.PublicKey, &claims))

	return claims, parsed.Headers[0]
}
