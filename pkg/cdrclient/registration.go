package cdrclient

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
)

const signingAlg = "PS256"

// RegisterWith gives a *ResponseError with the error code of the response when the data holder refuses the
// registration.
func (c *Client) RegisterWith(ctx context.Context, issuer string, redirectURIs []string) (string, error) {
	provider, err := c.provider(ctx, issuer)
	if err != nil {
		return "", err
	}

	if provider.RegistrationEndpoint == "" {
		return "", errors.New("cdrclient: the OpenID Provider configuration has no registration_endpoint")
	}

	ssa, err := c.softwareStatement(ctx)
	if err != nil {
		return "", err
	}

	claims := c.jwtClaims(c.cfg.SoftwareProductID, issuer)
	//nolint:gosec // G101 reads the protocol field token_endpoint_auth_method as a credential
	maps.Copy(claims, map[string]any{
		"token_endpoint_auth_method":        "private_key_jwt",
		"token_endpoint_auth_signing_alg":   signingAlg,
		"request_object_signing_alg":        signingAlg,
		"id_token_signed_response_alg":      signingAlg,
		"authorization_signed_response_alg": signingAlg,
		"grant_types":                       []string{"client_credentials", "authorization_code", "refresh_token"},
		"response_types":                    []string{"code"},
		"application_type":                  "web",
		"redirect_uris":                     redirectURIs,
		"software_statement":                ssa,
	})

	request, err := c.sign(claims)
	if err != nil {
		return "", err
	}

	resp, err := c.do(ctx, call{
		method: http.MethodPost, target: provider.RegistrationEndpoint,
		route: endpointRoute(provider.RegistrationEndpoint), mutual: true, contentType: "application/jwt",
		body: []byte(request), accept: http.StatusCreated,
	})
	if err != nil {
		return "", err
	}

	var registration struct {
		ClientID string `json:"client_id"`
	}
	if err := json.Unmarshal(resp.body, &registration); err != nil || registration.ClientID == "" {
		return "", errors.New("cdrclient: the registration response has no client_id")
	}

	return registration.ClientID, nil
}
