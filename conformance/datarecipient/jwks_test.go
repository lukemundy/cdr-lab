//go:build conformance

package datarecipient

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

func getPublic(t *testing.T, target string) (http.Header, []byte) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	require.NoError(t, err)

	resp, err := labtest.Client(t).Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))

	return resp.Header, body
}

// Verifies: DR-0703, DR-0730
func TestTheRegisterRecordHasTheURIsOfThePublicListener(t *testing.T) {
	product := registeredSoftwareProduct(t)
	public := labtest.Env(t, "DATARECIPIENT_PUBLIC_URL")

	assert.Equal(t, "ACTIVE", product.Status)
	assert.Equal(t, public+"/jwks", product.JWKSURI)
	assert.Equal(t, public, product.RecipientBaseURI)
	assert.Equal(t, public+"/sector-identifier.json", product.SectorIdentifierURI)
}

// Verifies: DR-0704, DR-0706
func TestThePublicListenerUsesTheTLSOfTheCDSWithACertificateFromThePublicCA(t *testing.T) {
	public := labtest.Env(t, "DATARECIPIENT_PUBLIC_URL")

	t.Run(
		"versions and suites",
		func(t *testing.T) { labtest.AssertAcceptsOnlyTheTLSVersionsAndSuitesThatTheCDSPermits(t, public) },
	)
	t.Run("certificate", func(t *testing.T) { labtest.AssertPresentsACertificateFromThePublicCAOnly(t, public) })
	t.Run("no client certificate", func(t *testing.T) { labtest.AssertDoesNotRequestAClientCertificate(t, public) })
}

// Verifies: DR-0709, CDRC-0012
func TestTheJWKSOfTheRegisterRecordHasPublicSigningKeysWithUniqueKeyIDs(t *testing.T) {
	header, body := getPublic(t, registeredSoftwareProduct(t).JWKSURI)

	assert.Equal(t, "application/json", header.Get("Content-Type"))
	assert.Equal(t, "no-cache", header.Get("Cache-Control"))

	var set jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(body, &set), string(body))
	require.NotEmpty(t, set.Keys, "the JWKS has a key")

	var members struct {
		Keys []map[string]any `json:"keys"`
	}
	require.NoError(t, json.Unmarshal(body, &members))

	kids := map[string]bool{}

	for i, key := range set.Keys {
		assert.True(t, key.IsPublic(), "key %s is a public key", key.KeyID)
		assert.True(t, key.Valid(), "key %s is valid", key.KeyID)
		assert.NotEmpty(t, key.KeyID)
		assert.False(t, kids[key.KeyID], "the kid %s is unique", key.KeyID)
		kids[key.KeyID] = true

		for _, member := range []string{"alg", "e", "key_ops", "kid", "kty", "n"} {
			assert.Contains(t, members.Keys[i], member, "key %s", key.KeyID)
		}
	}
}

// Verifies: DR-0731
func TestTheSectorIdentifierDocumentHasOnlyTheRedirectURIOfTheRegisterRecord(t *testing.T) {
	product := registeredSoftwareProduct(t)

	header, body := getPublic(t, product.SectorIdentifierURI)

	assert.Equal(t, "application/json", header.Get("Content-Type"))

	var uris []string
	require.NoError(t, json.Unmarshal(body, &uris), string(body))
	assert.Equal(t, product.RedirectURIs, uris)
}
