package cdrclient_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

func (p *participants) authorisationRequest() cdrclient.AuthorisationRequest {
	return cdrclient.AuthorisationRequest{
		Issuer: p.bankIssuer(), ClientID: clientID, RedirectURI: callbackURI,
		Scopes: []string{"openid", "bank:accounts.basic:read"}, SharingDuration: sharingDuration,
	}
}

// Verifies: CDRC-0014, CDRC-0060, CDRC-0061, CDRC-0062, CDRC-0063
func TestThePushedRequestHasTheAssertionAndASignedRequestObjectOnly(t *testing.T) {
	p := newParticipants(t)

	flow, err := p.client().PushAuthorisationRequest(t.Context(), p.authorisationRequest())
	require.NoError(t, err)

	requests := p.received(http.MethodPost, "/par")
	require.Len(t, requests, 1)
	require.Len(t, requests[0].clientCertificates, 1)
	assert.Equal(t, "application/x-www-form-urlencoded", requests[0].header.Get("Content-Type"))

	form := p.form(http.MethodPost, "/par")

	var names []string
	for name := range form {
		names = append(names, name)
	}

	assert.ElementsMatch(t, []string{"client_id", "client_assertion_type", "client_assertion", "request"}, names)
	assert.Equal(t, "urn:ietf:params:oauth:client-assertion-type:jwt-bearer", form.Get("client_assertion_type"))

	assertion, _ := p.claims(form.Get("client_assertion"))
	assert.Equal(t, clientID, assertion["iss"])
	assert.Equal(t, clientID, assertion["sub"])
	assert.Equal(t, p.bankIssuer(), assertion["aud"])

	claims, header := p.claims(form.Get("request"))
	assert.Equal(t, "PS256", header.Algorithm)
	assert.Equal(t, p.keys[0].ID, header.KeyID)

	now := float64(p.clock.Now().Unix())
	for name, want := range map[string]any{
		"iss": clientID, "client_id": clientID, "aud": p.bankIssuer(),
		"nbf": now, "iat": now, "exp": now + 600,
		"response_type": "code", "response_mode": "jwt", "redirect_uri": callbackURI,
		"scope": "openid bank:accounts.basic:read", "code_challenge_method": "S256",
		"state": flow.State, "nonce": flow.Nonce,
		"claims": map[string]any{
			"sharing_duration": sharingDuration.Seconds(),
			"id_token": map[string]any{
				"acr": map[string]any{"essential": true, "values": []any{"urn:cds.au:cdr:2"}},
			},
		},
	} {
		assert.Equal(t, want, claims[name], name)
	}

	_, err = uuid.Parse(claims["jti"].(string))
	require.NoError(t, err)
	assert.NotContains(t, claims, "cdr_arrangement_id")

	// 26 characters of base32 are 130 bits.
	assert.GreaterOrEqual(t, len(flow.State), 26)
	assert.GreaterOrEqual(t, len(flow.Nonce), 26)
	assert.Regexp(t, `^[A-Za-z0-9._~-]{43,128}$`, flow.CodeVerifier)

	challenge := sha256.Sum256([]byte(flow.CodeVerifier))
	assert.Equal(t, base64.RawURLEncoding.EncodeToString(challenge[:]), claims["code_challenge"])
}

// Verifies: CDRC-0061, CDRC-0063
func TestEachFlowHasANewStateNonceAndCodeVerifier(t *testing.T) {
	p := newParticipants(t)
	c := p.client()

	first, err := c.PushAuthorisationRequest(t.Context(), p.authorisationRequest())
	require.NoError(t, err)
	second, err := c.PushAuthorisationRequest(t.Context(), p.authorisationRequest())
	require.NoError(t, err)

	assert.NotEqual(t, first.State, second.State)
	assert.NotEqual(t, first.Nonce, second.Nonce)
	assert.NotEqual(t, first.CodeVerifier, second.CodeVerifier)
}

// Verifies: CDRC-0064
func TestTheAuthorisationURLHasOnlyTheClientIDAndTheRequestURI(t *testing.T) {
	p := newParticipants(t)

	flow, err := p.client().PushAuthorisationRequest(t.Context(), p.authorisationRequest())
	require.NoError(t, err)

	u, err := url.Parse(flow.AuthorisationURL)
	require.NoError(t, err)
	assert.Equal(t, p.public.URL+"/bank/authorize", u.Scheme+"://"+u.Host+u.Path)
	assert.Equal(t, url.Values{"client_id": {clientID}, "request_uri": {requestURI}}, u.Query())
}

func TestAPushedRequestThatTheBankRefusesGivesTheErrorCode(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /par", jsonHandler(http.StatusBadRequest, map[string]any{
		"error": "invalid_request_object", "error_description": "the request object is not valid",
	}))

	_, err := p.client().PushAuthorisationRequest(t.Context(), p.authorisationRequest())

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, "invalid_request_object", responseErr.Code)
}

func TestAPushedRequestResponseWithNoRequestURIIsAnError(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /par", jsonHandler(http.StatusCreated, map[string]any{"expires_in": 90}))

	_, err := p.client().PushAuthorisationRequest(t.Context(), p.authorisationRequest())

	require.ErrorContains(t, err, "request_uri")
}

// Verifies: CDRC-0070
func TestAValidResponseGivesTheCode(t *testing.T) {
	p := newParticipants(t)

	result, err := p.client().ValidateAuthorisationResponse(t.Context(),
		p.bankJWT(p.bankKeys[0], p.responseClaims()), p.responseCheck())

	require.NoError(t, err)
	assert.Equal(t, cdrclient.AuthorisationResponse{Code: flowCode}, result)
}

// Verifies: CDRC-0072
func TestAValidResponseWithAnErrorGivesTheErrorAndItsDescription(t *testing.T) {
	p := newParticipants(t)
	claims := with(p.responseClaims(), map[string]any{
		"code": nil, "error": "access_denied", "error_description": "The customer cancelled",
	})

	result, err := p.client().ValidateAuthorisationResponse(t.Context(), p.bankJWT(p.bankKeys[0], claims),
		p.responseCheck())

	require.NoError(t, err)
	assert.Equal(t, cdrclient.AuthorisationResponse{Error: "access_denied", ErrorDescription: "The customer cancelled"},
		result)
}

// Verifies: CDRC-0070, CDRC-0071, CDRC-0073
func TestTheLibraryRefusesAResponseThatIsNotValid(t *testing.T) {
	p := newParticipants(t)
	other, err := authserver.NewSigningKey()
	require.NoError(t, err)

	unsigned := func(claims map[string]any) string {
		signed := p.bankJWT(p.bankKeys[0], claims)
		parts := strings.Split(signed, ".")

		return base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." + parts[1] + "."
	}

	for name, response := range map[string]string{
		"a key that is not in the JWKS": p.bankJWT(authserver.SigningKey{ID: p.bankKeys[0].ID, Key: other.Key},
			p.responseClaims()),
		"a different issuer": p.bankJWT(p.bankKeys[0],
			with(p.responseClaims(), map[string]any{"iss": "https://other-bank.test"})),
		"a different audience": p.bankJWT(p.bankKeys[0],
			with(p.responseClaims(), map[string]any{"aud": "a-different-client"})),
		"no exp": p.bankJWT(p.bankKeys[0], with(p.responseClaims(), map[string]any{"exp": nil})),
		"an exp at the time of the check": p.bankJWT(p.bankKeys[0],
			with(p.responseClaims(), map[string]any{"exp": p.clock.Now().Unix()})),
		"a different state": p.bankJWT(p.bankKeys[0],
			with(p.responseClaims(), map[string]any{"state": "a-different-state"})),
		"no state":           p.bankJWT(p.bankKeys[0], with(p.responseClaims(), map[string]any{"state": nil})),
		"the algorithm none": unsigned(p.responseClaims()),
		"no code and no error": p.bankJWT(p.bankKeys[0],
			with(p.responseClaims(), map[string]any{"code": nil})),
		"not a JWT": "not-a-jwt",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := p.client().ValidateAuthorisationResponse(t.Context(), response, p.responseCheck())

			require.ErrorIs(t, err, cdrclient.ErrInvalidResponse)
		})
	}
}

func TestResponseStateGivesTheStateOfAResponseWithNoValidation(t *testing.T) {
	p := newParticipants(t)
	other, err := authserver.NewSigningKey()
	require.NoError(t, err)

	state, err := cdrclient.ResponseState(p.bankJWT(other, p.responseClaims()))
	require.NoError(t, err)
	assert.Equal(t, flowState, state)

	_, err = cdrclient.ResponseState("not-a-jwt")
	require.ErrorIs(t, err, cdrclient.ErrInvalidResponse)

	_, err = cdrclient.ResponseState(p.bankJWT(other, with(p.responseClaims(), map[string]any{"state": nil})))
	require.ErrorIs(t, err, cdrclient.ErrInvalidResponse)
}

// Verifies: CDRC-0023
func TestTheLibraryKeepsTheJWKSOfTheBankFor5Minutes(t *testing.T) {
	p := newParticipants(t)
	c := p.client()
	fetches := func() int { return len(p.received(http.MethodGet, "/bank/jwks")) }
	validate := func() error {
		_, err := c.ValidateAuthorisationResponse(t.Context(), p.bankJWT(p.currentBankKeys()[0], p.responseClaims()),
			p.responseCheck())

		return err
	}

	require.NoError(t, validate())
	p.clock.advance(4 * time.Minute)
	require.NoError(t, validate())
	assert.Equal(t, 1, fetches(), "a copy of less than 5 minutes")

	p.clock.advance(2 * time.Minute)
	require.NoError(t, validate())
	assert.Equal(t, 2, fetches(), "a copy of more than 5 minutes")
}

// Verifies: CDRC-0023
func TestAnUnknownKeyIDGetsTheJWKSAgainOneTimeEach10SecondsAtMost(t *testing.T) {
	p := newParticipants(t)
	c := p.client()
	fetches := func() int { return len(p.received(http.MethodGet, "/bank/jwks")) }
	validate := func(key authserver.SigningKey) error {
		_, err := c.ValidateAuthorisationResponse(t.Context(), p.bankJWT(key, p.responseClaims()), p.responseCheck())

		return err
	}

	require.NoError(t, validate(p.bankKeys[0]))
	p.clock.advance(11 * time.Second)

	rotated := p.rotateBankKey()
	require.NoError(t, validate(rotated))
	assert.Equal(t, 2, fetches(), "a new key ID gets the JWKS at once")

	unknown, err := authserver.NewSigningKey()
	require.NoError(t, err)
	require.ErrorIs(t, validate(unknown), cdrclient.ErrInvalidResponse)
	assert.Equal(t, 2, fetches(), "a second fetch within 10 seconds")

	p.clock.advance(11 * time.Second)
	require.ErrorIs(t, validate(unknown), cdrclient.ErrInvalidResponse)
	assert.Equal(t, 3, fetches(), "a fetch after 10 seconds")
}
