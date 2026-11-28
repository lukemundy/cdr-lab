package cdrclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"
)

var (
	ErrInvalidIDToken = errors.New("cdrclient: the ID token is not valid")
	// ErrGrantEnded is an invalid_grant from the token endpoint: the code or the refresh token is not valid any more.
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
	// SharingDuration is the sharing_duration of the request. With more than 0, the response must have a refresh token.
	SharingDuration time.Duration
}

type Tokens struct {
	AccessToken          string
	AccessTokenExpiresAt time.Time
	// RefreshToken is empty for a sharing duration of 0.
	RefreshToken     string
	CDRArrangementID string
}

func (c *Client) ExchangeCode(ctx context.Context, exchange CodeExchange) (Tokens, error) {
	provider, err := c.provider(ctx, exchange.Issuer)
	if err != nil {
		return Tokens{}, err
	}

	if provider.TokenEndpoint == "" {
		return Tokens{}, errors.New("cdrclient: the OpenID Provider configuration has no token_endpoint")
	}

	form, err := c.clientAuthentication(exchange.ClientID, exchange.Issuer)
	if err != nil {
		return Tokens{}, err
	}

	form.Set("grant_type", "authorization_code")
	form.Set("code", exchange.Code)
	form.Set("redirect_uri", exchange.RedirectURI)
	form.Set("code_verifier", exchange.CodeVerifier)

	requested := c.now()

	resp, err := c.do(ctx, call{
		method: http.MethodPost, target: provider.TokenEndpoint, route: endpointRoute(provider.TokenEndpoint),
		mutual: true, contentType: formContentType, body: []byte(form.Encode()), accept: http.StatusOK,
	})
	if responseErr, ok := errors.AsType[*ResponseError](err); ok && responseErr.Code == "invalid_grant" {
		return Tokens{}, fmt.Errorf("%w: %w", ErrGrantEnded, err)
	}

	if err != nil {
		return Tokens{}, err
	}

	var body tokenResponse
	if err := json.Unmarshal(resp.body, &body); err != nil {
		return Tokens{}, fmt.Errorf("cdrclient: the token response: %w", err)
	}

	if err := body.missing(exchange.SharingDuration > 0); err != nil {
		return Tokens{}, err
	}

	if err := c.verifyIDToken(ctx, body.IDToken, exchange); err != nil {
		return Tokens{}, err
	}

	return Tokens{
		AccessToken:          body.AccessToken,
		AccessTokenExpiresAt: requested.Add(time.Duration(body.ExpiresIn) * time.Second),
		RefreshToken:         body.RefreshToken,
		CDRArrangementID:     body.CDRArrangementID,
	}, nil
}

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	IDToken          string `json:"id_token"`
	ExpiresIn        int64  `json:"expires_in"`
	CDRArrangementID string `json:"cdr_arrangement_id"`
}

func (r tokenResponse) missing(refreshTokenRequired bool) error {
	var missing []string

	if r.AccessToken == "" {
		missing = append(missing, "access_token")
	}

	if r.IDToken == "" {
		missing = append(missing, "id_token")
	}

	if r.ExpiresIn <= 0 {
		missing = append(missing, "expires_in")
	}

	if refreshTokenRequired && r.RefreshToken == "" {
		missing = append(missing, "refresh_token")
	}

	if len(missing) > 0 {
		return fmt.Errorf("cdrclient: the token response has no %v", missing)
	}

	return nil
}

func (c *Client) verifyIDToken(ctx context.Context, idToken string, exchange CodeExchange) error {
	var claims struct {
		Nonce string `json:"nonce"`
		ACR   string `json:"acr"`
	}

	if err := c.verifyJWT(ctx, idToken, expectedJWT{issuer: exchange.Issuer, clientID: exchange.ClientID},
		ErrInvalidIDToken, &claims); err != nil {
		return err
	}

	switch {
	case claims.Nonce == "" || claims.Nonce != exchange.Nonce:
		return fmt.Errorf("%w: the nonce is not the nonce of the flow", ErrInvalidIDToken)
	case !slices.Contains(acceptedACRs, claims.ACR):
		return fmt.Errorf("%w: the acr is not %v", ErrInvalidIDToken, acceptedACRs)
	}

	return nil
}
