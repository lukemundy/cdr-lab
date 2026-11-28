package cdrclient_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

var redirectURIs = []string{"https://localhost:8585/connect/callback"}

// Verifies: CDRC-0040, CDRC-0041, CDRC-0042, CDRC-0043
func TestTheLibraryRegistersWithASignedJWTAndANewSSA(t *testing.T) {
	p := newParticipants(t)

	id, err := p.client().RegisterWith(t.Context(), p.bankIssuer(), redirectURIs)

	require.NoError(t, err)
	assert.Equal(t, clientID, id)

	requests := p.received(http.MethodPost, "/register")
	require.Len(t, requests, 1)
	assert.Equal(t, "application/jwt", requests[0].header.Get("Content-Type"))
	require.Len(t, requests[0].clientCertificates, 1)

	claims, header := p.claims(string(requests[0].body))
	assert.Equal(t, "PS256", header.Algorithm)
	assert.Equal(t, p.keys[0].ID, header.KeyID)

	assert.InDelta(t, 60, claims["exp"].(float64)-claims["iat"].(float64), 0)
	assert.NotEmpty(t, claims["jti"])

	//nolint:gosec // G101 reads the protocol field token_endpoint_auth_method as a credential
	for name, want := range map[string]any{
		"iss":                               softwareProductID,
		"aud":                               p.bankIssuer(),
		"token_endpoint_auth_method":        "private_key_jwt",
		"token_endpoint_auth_signing_alg":   "PS256",
		"request_object_signing_alg":        "PS256",
		"id_token_signed_response_alg":      "PS256",
		"authorization_signed_response_alg": "PS256",
		"grant_types":                       []any{"client_credentials", "authorization_code", "refresh_token"},
		"response_types":                    []any{"code"},
		"application_type":                  "web",
		"redirect_uris":                     []any{redirectURIs[0]},
		"software_statement":                ssaValue,
	} {
		assert.Equal(t, want, claims[name], name)
	}

	for _, name := range []string{
		"id_token_encrypted_response_alg", "id_token_encrypted_response_enc",
		"authorization_encrypted_response_alg", "authorization_encrypted_response_enc",
	} {
		assert.NotContains(t, claims, name)
	}

	// Each registration gets a new SSA.
	_, err = p.client().RegisterWith(t.Context(), p.bankIssuer(), redirectURIs)
	require.NoError(t, err)
	assert.Len(t, p.received(http.MethodGet, "/cdr-register/v1/all/data-recipients/brands/"+recipientBrandID+
		"/software-products/"+softwareProductID+"/ssa"), 2)
}

// Verifies: CDRC-0043
func TestTheLibraryRefusesARegistrationResponseWithNoClientID(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /register", jsonHandler(http.StatusCreated, map[string]any{"client_name": "Sorrel Web"}))

	_, err := p.client().RegisterWith(t.Context(), p.bankIssuer(), redirectURIs)

	require.ErrorContains(t, err, "client_id")
}

// Verifies: CDRC-0044
func TestTheLibraryGivesTheErrorOfAFailedRegistration(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /register", jsonHandler(http.StatusBadRequest, map[string]any{
		"error": "invalid_software_statement", "error_description": "Duplicate registrations are not permitted",
	}))

	_, err := p.client().RegisterWith(t.Context(), p.bankIssuer(), redirectURIs)

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, http.StatusBadRequest, responseErr.Status)
	assert.Equal(t, "invalid_software_statement", responseErr.Code)
	assert.NotContains(t, err.Error(), "Duplicate")
}
