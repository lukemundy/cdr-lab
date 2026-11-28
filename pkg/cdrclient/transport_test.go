package cdrclient_test

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

// Verifies: CDRC-0001
func TestAnMTLSCallUsesTheClientCertificateAndTrustsOnlyTheCDRCAs(t *testing.T) {
	p := newParticipants(t)

	_, err := p.client().DataHolderBrands(t.Context())
	require.NoError(t, err)

	token := p.received(http.MethodPost, "/idp/connect/token")
	require.Len(t, token, 1)
	require.Len(t, token[0].clientCertificates, 1)
	assert.Equal(t, p.clientCert.cert.Leaf.Raw, token[0].clientCertificates[0].Raw)

	// A secure endpoint with a certificate from the public CA is not trusted.
	cfg := p.config()
	cfg.CDRCAs = p.publicCA.pool()
	_, err = p.clientWith(cfg).DataHolderBrands(t.Context())
	require.ErrorContains(t, err, "certificate")
}

// Verifies: CDRC-0002
func TestATLSCallSendsNoClientCertificateAndTrustsOnlyThePublicRoots(t *testing.T) {
	p := newParticipants(t)

	_, err := p.client().DataRecipients(t.Context())
	require.NoError(t, err)

	recipients := p.received(http.MethodGet, "/cdr-register/v1/all/data-recipients")
	require.Len(t, recipients, 1)
	assert.Empty(t, recipients[0].clientCertificates)

	cfg := p.config()
	cfg.PublicRoots = p.cdrCA.pool()
	_, err = p.clientWith(cfg).DataRecipients(t.Context())
	require.ErrorContains(t, err, "certificate")
}

// Verifies: CDRC-0003
func TestACallRefusesAVersionOrASuiteThatTheCDSDoesNotPermit(t *testing.T) {
	p := newParticipants(t)

	for desc, cfg := range map[string]*tls.Config{
		"TLS 1.1": {MaxVersion: tls.VersionTLS11},
		"a TLS 1.2 suite that the CDS does not permit": {
			MaxVersion: tls.VersionTLS12, CipherSuites: []uint16{tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305},
		},
	} {
		server := httptest.NewUnstartedServer(http.HandlerFunc(p.serve))
		cfg.Certificates = []tls.Certificate{p.publicCA.issue(t, x509.ExtKeyUsageServerAuth)}
		server.TLS = cfg
		server.StartTLS()

		c := p.config()
		c.RegisterPublicBaseURI = server.URL
		_, err := p.clientWith(c).DataRecipients(t.Context())

		require.Error(t, err, desc)
		assert.Empty(t, p.received(http.MethodGet, "/cdr-register/v1/all/data-recipients"), desc)
		server.Close()
	}
}

// Verifies: CDRC-0004
func TestANewConnectionUsesTheCertificateThatTheServiceGivesAtThatTime(t *testing.T) {
	p := newParticipants(t)
	// Each call makes a new connection, and gets a new token.
	p.secure.Config.SetKeepAlivesEnabled(false)
	p.handle("POST /idp/connect/token", jsonHandler(http.StatusOK, map[string]any{
		"access_token": registerToken, "expires_in": 1,
	}))

	c := p.client()
	_, err := c.DataHolderBrands(t.Context())
	require.NoError(t, err)

	renewed := p.cdrCA.issue(t, x509.ExtKeyUsageClientAuth)
	p.clientCert.set(renewed)

	_, err = c.DataHolderBrands(t.Context())
	require.NoError(t, err)

	token := p.received(http.MethodPost, "/idp/connect/token")
	require.Len(t, token, 2)
	assert.Equal(t, renewed.Leaf.Raw, token[1].clientCertificates[0].Raw)
}

// Verifies: CDRC-0005
func TestARedirectIsAnError(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET /cdr-register/v1/all/data-recipients", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/elsewhere", http.StatusFound)
	})

	_, err := p.client().DataRecipients(t.Context())

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, http.StatusFound, responseErr.Status)
	assert.Empty(t, p.received(http.MethodGet, "/elsewhere"))
}

// Verifies: CDRC-0006
func TestEachCallStopsAfter30Seconds(t *testing.T) {
	mutual, public := newParticipants(t).client().HTTPClients()

	assert.Equal(t, "30s", cdrclient.CallTimeout.String())
	assert.Equal(t, cdrclient.CallTimeout, mutual.Timeout)
	assert.Equal(t, cdrclient.CallTimeout, public.Timeout)
}

// Verifies: CDRC-0007
func TestABodyLargerThan10MiBIsRefused(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET /cdr-register/v1/all/data-recipients", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"x":"` + strings.Repeat("a", cdrclient.MaxResponseBody) + `"}`))
	})

	_, err := p.client().DataRecipients(t.Context())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "10 MiB")
}
