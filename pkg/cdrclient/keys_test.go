package cdrclient_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

// Verifies: CDRC-0011, CDRC-0013
func TestTheLibraryRefusesAShortKeyAndTwoKeysWithTheSameKid(t *testing.T) {
	p := newParticipants(t)

	short, err := rsa.GenerateKey(rand.Reader, 1024) //nolint:gosec // G403: the test needs a key that is too short
	require.NoError(t, err)

	for desc, keys := range map[string][]authserver.SigningKey{
		"no key":       nil,
		"a short key":  {{ID: "short", Key: short}},
		"the same kid": {p.keys[0], {ID: p.keys[0].ID, Key: p.keys[0].Key}},
		"no key ID":    {{Key: p.keys[0].Key}},
		"no RSA key":   {{ID: "empty"}},
	} {
		cfg := p.config()
		cfg.SigningKeys = keys

		_, err := cdrclient.New(cfg)
		require.Error(t, err, desc)
	}
}

// Verifies: CDRC-0012
func TestTheJWKSHasThePublicKeyOfEachSigningKeyAndNoPrivateKey(t *testing.T) {
	p := newParticipants(t)
	second, err := authserver.NewSigningKey()
	require.NoError(t, err)

	cfg := p.config()
	cfg.SigningKeys = append(cfg.SigningKeys, second)

	data, err := json.Marshal(p.clientWith(cfg).JWKS())
	require.NoError(t, err)

	var jwks struct {
		Keys []map[string]any `json:"keys"`
	}
	require.NoError(t, json.Unmarshal(data, &jwks))
	require.Len(t, jwks.Keys, 2)

	for i, key := range jwks.Keys {
		names := make([]string, 0, len(key))
		for name := range key {
			names = append(names, name)
		}

		assert.ElementsMatch(t, []string{"alg", "e", "key_ops", "kid", "kty", "n"}, names)
		assert.Equal(t, cfg.SigningKeys[i].ID, key["kid"])
	}
}

// Verifies: CDRC-0010, CDRC-0014, CDRC-0015, CDRC-0016, CDRC-0017
func TestTheRegisterTokenRequestHasANewPrivateKeyJWTAssertion(t *testing.T) {
	p := newParticipants(t)
	c := p.client()

	_, err := c.DataHolderBrands(t.Context())
	require.NoError(t, err)

	// The token expires, so the next call gets a new token with a new assertion.
	p.clock.advance(5 * time.Minute)

	_, err = c.DataHolderBrands(t.Context())
	require.NoError(t, err)

	requests := p.received(http.MethodPost, "/idp/connect/token")
	require.Len(t, requests, 2)

	jtis := map[string]bool{}

	for _, r := range requests {
		assert.Equal(t, "application/x-www-form-urlencoded", r.header.Get("Content-Type"))
		form, err := url.ParseQuery(string(r.body))
		require.NoError(t, err)

		assert.Equal(t, "urn:ietf:params:oauth:client-assertion-type:jwt-bearer", form.Get("client_assertion_type"))

		claims, header := p.claims(form.Get("client_assertion"))
		assert.Equal(t, "PS256", header.Algorithm)
		assert.Equal(t, p.keys[0].ID, header.KeyID)
		assert.Equal(t, softwareProductID, claims["iss"])
		assert.Equal(t, softwareProductID, claims["sub"])
		assert.Equal(t, p.registerIssuer(), claims["aud"])
		assert.InDelta(t, 60, claims["exp"].(float64)-claims["iat"].(float64), 0)

		jti, _ := claims["jti"].(string)
		_, err = uuid.Parse(jti)
		require.NoError(t, err)

		jtis[jti] = true
	}

	assert.Len(t, jtis, 2)
}
