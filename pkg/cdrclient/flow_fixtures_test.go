package cdrclient_test

import (
	"maps"
	"net/url"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

const (
	flowState        = "state-of-the-flow-with-128-bits"
	flowNonce        = "nonce-of-the-flow-with-128-bits"
	flowVerifier     = "verifier-of-the-flow-with-43-characters-at-least"
	flowCode         = "code-of-the-flow"
	accessToken      = "access-token-of-the-connection"
	refreshToken     = "refresh-token-of-the-connection"
	arrangementID    = "5e4b0f0e-8f2a-4c11-9d55-2a7c0e1f9b31"
	callbackURI      = "https://localhost:8585/connect/callback"
	sharingDuration  = 90 * 24 * time.Hour
	accessTokenLife  = 300
	responseLifetime = 10 * time.Minute
)

func (p *participants) currentBankKeys() []authserver.SigningKey {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.bankKeys
}

// rotateBankKey gives the JWKS of the bank a new key in place of the old key.
func (p *participants) rotateBankKey() authserver.SigningKey {
	p.t.Helper()

	key, err := authserver.NewSigningKey()
	require.NoError(p.t, err)

	p.mu.Lock()
	defer p.mu.Unlock()

	p.bankKeys = []authserver.SigningKey{key}

	return key
}

// bankJWT signs the claims as the bank, with the key and the algorithm that the test gives.
func (p *participants) bankJWT(key authserver.SigningKey, claims map[string]any) string {
	p.t.Helper()

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.PS256, Key: jose.JSONWebKey{Key: key.Key, KeyID: key.ID}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	require.NoError(p.t, err)

	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(p.t, err)

	return token
}

// with gives a copy of claims with the changes. A nil value removes the claim.
func with(claims map[string]any, changes map[string]any) map[string]any {
	out := maps.Clone(claims)

	for name, value := range changes {
		if value == nil {
			delete(out, name)
		} else {
			out[name] = value
		}
	}

	return out
}

func (p *participants) responseClaims() map[string]any {
	return map[string]any{
		"iss":   p.bankIssuer(),
		"aud":   clientID,
		"exp":   p.clock.Now().Add(responseLifetime).Unix(),
		"state": flowState,
		"code":  flowCode,
	}
}

func (p *participants) idTokenClaims() map[string]any {
	now := p.clock.Now()

	return map[string]any{
		"iss":   p.bankIssuer(),
		"sub":   "pairwise-subject",
		"aud":   clientID,
		"iat":   now.Unix(),
		"exp":   now.Add(10 * time.Minute).Unix(),
		"nonce": flowNonce,
		"acr":   "urn:cds.au:cdr:2",
	}
}

// tokenResponse gives the response of the token endpoint with the changes. A nil value removes the member.
func (p *participants) tokenResponse(changes map[string]any) map[string]any {
	return with(map[string]any{
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"id_token":           p.bankJWT(p.currentBankKeys()[0], p.idTokenClaims()),
		"token_type":         "Bearer",
		"expires_in":         accessTokenLife,
		"scope":              "openid bank:accounts.basic:read",
		"cdr_arrangement_id": arrangementID,
	}, changes)
}

func (p *participants) responseCheck() cdrclient.ResponseCheck {
	return cdrclient.ResponseCheck{Issuer: p.bankIssuer(), ClientID: clientID, State: flowState}
}

func (p *participants) codeExchange() cdrclient.CodeExchange {
	return cdrclient.CodeExchange{
		Issuer: p.bankIssuer(), ClientID: clientID, RedirectURI: callbackURI, Code: flowCode,
		CodeVerifier: flowVerifier, Nonce: flowNonce, SharingDuration: sharingDuration,
	}
}

// form parses the form body of the only request to the path.
func (p *participants) form(method, path string) url.Values {
	p.t.Helper()

	requests := p.received(method, path)
	require.Len(p.t, requests, 1)

	form, err := url.ParseQuery(string(requests[0].body))
	require.NoError(p.t, err)

	return form
}
