package cdrclient_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

const newRefreshToken = "new-refresh-token-of-the-connection"

func (p *participants) refresh() cdrclient.Refresh {
	return cdrclient.Refresh{Issuer: p.bankIssuer(), ClientID: clientID, RefreshToken: refreshToken}
}

// refreshIDToken is the ID token of a refresh response, which has no nonce.
func (p *participants) refreshIDToken() string {
	return p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), map[string]any{"nonce": nil}))
}

// Verifies: CDRC-0014, CDRC-0085
func TestTheLibraryRefreshesTheAccessTokenWithTheRefreshTokenGrant(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
		jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"id_token": p.refreshIDToken()}))(w, r)
	})

	tokens, err := p.client().RefreshTokens(t.Context(), p.refresh())
	require.NoError(t, err)

	assert.Equal(t, cdrclient.Tokens{
		AccessToken: accessToken, RefreshToken: refreshToken, CDRArrangementID: arrangementID,
		AccessTokenExpiresAt: p.clock.Now().Add(accessTokenLife * time.Second),
	}, tokens)

	form := p.form(http.MethodPost, "/token")
	for name, want := range map[string]string{
		"grant_type": "refresh_token", "refresh_token": refreshToken, "client_id": clientID,
		"client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
	} {
		assert.Equal(t, want, form.Get(name), name)
	}

	assert.Empty(t, form.Get("code"))
	require.Len(t, p.received(http.MethodPost, "/token")[0].clientCertificates, 1)
}

// Verifies: CDRC-0085
func TestARefreshGivesTheNewRefreshTokenOfTheResponse(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
		jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"refresh_token": newRefreshToken}))(w, r)
	})

	tokens, err := p.client().RefreshTokens(t.Context(), p.refresh())

	require.NoError(t, err)
	assert.Equal(t, newRefreshToken, tokens.RefreshToken)
}

// Verifies: CDRC-0085, CDRC-0087
func TestARefreshResponseWithNoIDTokenAndNoRefreshTokenIsValid(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
		jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{
			"id_token": nil, "refresh_token": nil, "cdr_arrangement_id": nil,
		}))(w, r)
	})

	tokens, err := p.client().RefreshTokens(t.Context(), p.refresh())

	require.NoError(t, err)
	assert.Equal(t, refreshToken, tokens.RefreshToken)
	assert.Equal(t, accessToken, tokens.AccessToken)
}

// Verifies: CDRC-0085
func TestTheLibraryRefusesARefreshResponseWithNoAccessTokenOrNoExpiry(t *testing.T) {
	for _, name := range []string{"access_token", "expires_in"} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
				jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{name: nil}))(w, r)
			})

			_, err := p.client().RefreshTokens(t.Context(), p.refresh())

			require.ErrorContains(t, err, name)
		})
	}
}

// Verifies: CDRC-0087
func TestTheLibraryValidatesTheIDTokenOfARefreshResponseExceptTheNonce(t *testing.T) {
	for name, tc := range map[string]struct {
		changes map[string]any
		valid   bool
	}{
		"no nonce":            {changes: map[string]any{"nonce": nil}, valid: true},
		"a different nonce":   {changes: map[string]any{"nonce": "a-different-nonce"}, valid: true},
		"a different issuer":  {changes: map[string]any{"iss": "https://other-bank.test"}},
		"a different aud":     {changes: map[string]any{"aud": "a-different-client"}},
		"an exp in the past":  {changes: map[string]any{"exp": time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()}},
		"the acr 1":           {changes: map[string]any{"acr": "urn:cds.au:cdr:1"}},
		"an audience list":    {changes: map[string]any{"aud": []string{"another", clientID}}, valid: true},
		"the acr 3":           {changes: map[string]any{"acr": "urn:cds.au:cdr:3"}, valid: true},
		"no acr in the token": {changes: map[string]any{"acr": nil}},
	} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("POST /token", func(w http.ResponseWriter, r *http.Request) {
				idToken := p.bankJWT(p.bankKeys[0], with(p.idTokenClaims(), tc.changes))
				jsonHandler(http.StatusOK, p.tokenResponse(map[string]any{"id_token": idToken}))(w, r)
			})

			_, err := p.client().RefreshTokens(t.Context(), p.refresh())

			if tc.valid {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, cdrclient.ErrInvalidIDToken)
			}
		})
	}
}

// Verifies: CDRC-0086
func TestInvalidGrantFromARefreshIsAGrantThatEnded(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", jsonHandler(http.StatusBadRequest, map[string]any{"error": "invalid_grant"}))

	_, err := p.client().RefreshTokens(t.Context(), p.refresh())

	require.ErrorIs(t, err, cdrclient.ErrGrantEnded)
}

// Verifies: CDRC-0086
func TestADifferentErrorOfARefreshIsNotAGrantThatEnded(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST /token", jsonHandler(http.StatusBadRequest, map[string]any{"error": "unauthorized_client"}))

	_, err := p.client().RefreshTokens(t.Context(), p.refresh())

	require.NotErrorIs(t, err, cdrclient.ErrGrantEnded)

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, "unauthorized_client", responseErr.Code)
}
