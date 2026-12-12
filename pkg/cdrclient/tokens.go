package cdrclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"
)

var (
	ErrInvalidIDToken = errors.New("cdrclient: the ID token is not valid")
	// ErrGrantEnded is an invalid_grant from the token endpoint: the code or the refresh token is no longer valid.
	ErrGrantEnded = errors.New("cdrclient: the grant ended")
)

var acceptedACRs = []string{acrCDR2, "urn:cds.au:cdr:3"}

type CodeExchange struct {
	Issuer       string
	ClientID     string
	RedirectURI  string
	Code         string
	CodeVerifier string
	Nonce        string
	// SharingDuration is the sharing_duration of the request. When more than 0, the response must have a refresh token.
	SharingDuration time.Duration
}

type Tokens struct {
	AccessToken          string
	AccessTokenExpiresAt time.Time
	// RefreshToken is empty when the sharing duration is 0.
	RefreshToken     string
	CDRArrangementID string
}

type Refresh struct {
	Issuer       string
	ClientID     string
	RefreshToken string
}

func (c *Client) ExchangeCode(ctx context.Context, exchange CodeExchange) (Tokens, error) {
	form, err := c.clientAuthentication(exchange.ClientID, exchange.Issuer)
	if err != nil {
		return Tokens{}, err
	}

	form.Set("grant_type", "authorization_code")
	form.Set("code", exchange.Code)
	form.Set("redirect_uri", exchange.RedirectURI)
	form.Set("code_verifier", exchange.CodeVerifier)

	body, requested, err := c.requestTokens(ctx, exchange.Issuer, form)
	if err != nil {
		return Tokens{}, err
	}

	if err := body.missing(requiredTokens{idToken: true, refreshToken: exchange.SharingDuration > 0}); err != nil {
		return Tokens{}, err
	}

	claims, err := c.verifyIDToken(ctx, body.IDToken, expectedJWT{issuer: exchange.Issuer, clientID: exchange.ClientID})
	if err != nil {
		return Tokens{}, err
	}

	if claims.Nonce == "" || claims.Nonce != exchange.Nonce {
		return Tokens{}, fmt.Errorf("%w: the nonce is not the nonce of the flow", ErrInvalidIDToken)
	}

	return body.tokens(requested), nil
}

// RefreshTokens returns the request's refresh token when the response has no new refresh token.
func (c *Client) RefreshTokens(ctx context.Context, refresh Refresh) (Tokens, error) {
	form, err := c.clientAuthentication(refresh.ClientID, refresh.Issuer)
	if err != nil {
		return Tokens{}, err
	}

	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh.RefreshToken)

	body, requested, err := c.requestTokens(ctx, refresh.Issuer, form)
	if err != nil {
		return Tokens{}, err
	}

	if err := body.missing(requiredTokens{}); err != nil {
		return Tokens{}, err
	}

	if body.IDToken != "" {
		expected := expectedJWT{issuer: refresh.Issuer, clientID: refresh.ClientID}
		if _, err := c.verifyIDToken(ctx, body.IDToken, expected); err != nil {
			return Tokens{}, err
		}
	}

	if body.RefreshToken == "" {
		body.RefreshToken = refresh.RefreshToken
	}

	return body.tokens(requested), nil
}

// requestTokens posts the form to the token endpoint, and returns the response and the time of the request.
func (c *Client) requestTokens(ctx context.Context, issuer string, form url.Values) (tokenResponse, time.Time, error) {
	provider, err := c.provider(ctx, issuer)
	if err != nil {
		return tokenResponse{}, time.Time{}, err
	}

	if provider.TokenEndpoint == "" {
		return tokenResponse{}, time.Time{},
			errors.New("cdrclient: the OpenID Provider configuration has no token_endpoint")
	}

	requested := c.now()

	resp, err := c.do(ctx, call{
		method: http.MethodPost, target: provider.TokenEndpoint, route: endpointRoute(provider.TokenEndpoint),
		mutual: true, contentType: formContentType, body: []byte(form.Encode()), accept: http.StatusOK,
	})
	if responseErr, ok := errors.AsType[*ResponseError](err); ok && responseErr.Code == "invalid_grant" {
		return tokenResponse{}, time.Time{}, fmt.Errorf("%w: %w", ErrGrantEnded, err)
	}

	if err != nil {
		return tokenResponse{}, time.Time{}, err
	}

	var body tokenResponse
	if err := json.Unmarshal(resp.body, &body); err != nil {
		return tokenResponse{}, time.Time{}, fmt.Errorf("cdrclient: the token response: %w", err)
	}

	return body, requested, nil
}

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	IDToken          string `json:"id_token"`
	ExpiresIn        int64  `json:"expires_in"`
	CDRArrangementID string `json:"cdr_arrangement_id"`
}

func (r tokenResponse) tokens(requested time.Time) Tokens {
	return Tokens{
		AccessToken:          r.AccessToken,
		AccessTokenExpiresAt: requested.Add(time.Duration(r.ExpiresIn) * time.Second),
		RefreshToken:         r.RefreshToken,
		CDRArrangementID:     r.CDRArrangementID,
	}
}

// requiredTokens are the tokens that a response must contain in addition to the access token.
type requiredTokens struct {
	idToken, refreshToken bool
}

func (r tokenResponse) missing(required requiredTokens) error {
	var missing []string

	if r.AccessToken == "" {
		missing = append(missing, "access_token")
	}

	if required.idToken && r.IDToken == "" {
		missing = append(missing, "id_token")
	}

	if r.ExpiresIn <= 0 {
		missing = append(missing, "expires_in")
	}

	if required.refreshToken && r.RefreshToken == "" {
		missing = append(missing, "refresh_token")
	}

	if len(missing) > 0 {
		return fmt.Errorf("cdrclient: the token response has no %v", missing)
	}

	return nil
}

type idTokenClaims struct {
	Nonce string `json:"nonce"`
	ACR   string `json:"acr"`
}

// verifyIDToken does not check the nonce, because the ID token of a refresh has no nonce.
func (c *Client) verifyIDToken(ctx context.Context, idToken string, expected expectedJWT) (idTokenClaims, error) {
	var claims idTokenClaims

	if err := c.verifyJWT(ctx, idToken, expected, ErrInvalidIDToken, &claims); err != nil {
		return idTokenClaims{}, err
	}

	if !slices.Contains(acceptedACRs, claims.ACR) {
		return idTokenClaims{}, fmt.Errorf("%w: the acr is not %v", ErrInvalidIDToken, acceptedACRs)
	}

	return claims, nil
}
