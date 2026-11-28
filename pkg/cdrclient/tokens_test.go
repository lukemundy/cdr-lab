package cdrclient_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

// Verifies: CDRC-0014, CDRC-0080, CDRC-0082
func TestTheLibraryExchangesTheCodeWithTheVerifierAndGivesTheTokensAndTheArrangement(t *testing.T) {
	p := newParticipants(t)

	tokens, err := p.client().ExchangeCode(t.Context(), p.codeExchange())
	require.NoError(t, err)

	assert.Equal(t, cdrclient.Tokens{
		AccessToken: accessToken, RefreshToken: refreshToken, CDRArrangementID: arrangementID,
		AccessTokenExpiresAt: p.clock.Now().Add(accessTokenLife * time.Second),
	}, tokens)

	requests := p.received(http.MethodPost, "/token")
	require.Len(t, requests, 1)
	require.Len(t, requests[0].clientCertificates, 1)

	form := p.form(http.MethodPost, "/token")
	for name, want := range map[string]string{
		"grant_type": "authorization_code", "code": flowCode, "redirect_uri": callbackURI,
		"code_verifier": flowVerifier, "client_id": clientID,
		"client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
	} {
		assert.Equal(t, want, form.Get(name), name)
	}

	assertion, _ := p.claims(form.Get("client_assertion"))
	assert.Equal(t, clientID, assertion["iss"])
	assert.Equal(t, p.bankIssuer(), assertion["aud"])
}

// Verifies: CDRC-0081
func TestTheLibraryRefusesATokenResponseWithNoRequiredToken(t *testing.T) {
	for _, name := range []string{"access_token", "id_token", "expires_in", "refresh_token"} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
				jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{name: nil}))(w, r)
			})

			_, err := p.client().ExchangeCode(t.Context(), p.codeExchange())

			require.ErrorContains(t, err, name)
		})
	}
}

// Verifies: CDRC-0081
func TestARefreshTokenIsOptionalForASharingDurationOf0(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
		jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"refresh_token": nil}))(w, r)
	})
	exchange := p.codeExchange()
	exchange.SharingDuration = 0

	tokens, err := p.client().ExchangeCode(t.Context(), exchange)

	require.NoError(t, err)
	assert.Empty(t, tokens.RefreshToken)
}

// Verifies: CDRC-0083
func TestTheLibraryAcceptsAnIDTokenWithAnAudienceListAndTheACR3(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
		idToken := p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{
			"aud": []string{"another-audience", clientID}, "acr": "urn:cds.au:cdr:3",
		}))
		jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"id_token": idToken}))(w, r)
	})

	_, err := p.client().ExchangeCode(t.Context(), p.codeExchange())

	require.NoError(t, err)
}

// Verifies: CDRC-0083, CDRC-0084
func TestTheLibraryRefusesATokenResponseWithAnIDTokenThatIsNotValid(t *testing.T) {
	for name, idToken := range map[string]func(p *participants) string{
		"a key that is not in the JWKS": func(p *participants) string {
			other, err := authserver.NewSigningKey()
			require.NoError(p.t, err)

			return p.bankJWT(authserver.SigningKey{ID: p.bankKeys[0].ID, Key: other.Key}, p.idTokenClaims())
		},
		"a different issuer": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"iss": "https://other-bank.test"}))
		},
		"a different audience": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"aud": "a-different-client"}))
		},
		"an exp at the time of the check": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"exp": p.clock.Now().Unix()}))
		},
		"a different nonce": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"nonce": "a-different-nonce"}))
		},
		"no nonce": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"nonce": nil}))
		},
		"the acr 1": func(p *participants) string {
			return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"acr": "urn:cds.au:cdr:1"}))
		},
		"an encrypted ID token": func(*participants) string {
			return strings.Join([]string{"eyJhbGciOiJSU0EtT0FFUCJ9", "key", "iv", "ciphertext", "tag"}, ".")
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
				jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"id_token": idToken(p)}))(w, r)
			})

			_, err := p.client().ExchangeCode(t.Context(), p.codeExchange())

			require.ErrorIs(t, err, cdrclient.ErrInvalidIDToken)
		})
	}
}

// Verifies: CDRC-0086
func TestInvalidGrantFromTheTokenEndpointIsAGrantThatEnded(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", jsonHandler(http.StatusBadRequest, map[string]any{"error": "invalid_grant"}))

	_, err := p.client().ExchangeCode(t.Context(), p.codeExchange())

	require.ErrorIs(t, err, cdrclient.ErrGrantEnded)

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, http.StatusBadRequest, responseErr.Status)
}
