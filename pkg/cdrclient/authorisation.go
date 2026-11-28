package cdrclient

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	requestObjectLifetime = 10 * time.Minute
	acrCDR2               = "urn:cds.au:cdr:2"
	verifierBytes         = 32
)

// ErrInvalidResponse is an authorisation response that the library refuses. The flow must not continue.
var ErrInvalidResponse = errors.New("cdrclient: the authorisation response is not valid")

type AuthorisationRequest struct {
	// Issuer is the infosecBaseUri of the data holder brand.
	Issuer      string
	ClientID    string
	RedirectURI string
	// Scopes are all the scopes of the request object, with openid.
	Scopes          []string
	SharingDuration time.Duration
}

// AuthorisationFlow is a flow after the pushed authorisation request. The service keeps State, Nonce and CodeVerifier
// on the server, and sends the browser to AuthorisationURL.
type AuthorisationFlow struct {
	AuthorisationURL string
	State            string
	Nonce            string
	CodeVerifier     string
}

func (c *Client) PushAuthorisationRequest(ctx context.Context, req AuthorisationRequest) (AuthorisationFlow, error) {
	provider, err := c.provider(ctx, req.Issuer)
	if err != nil {
		return AuthorisationFlow{}, err
	}

	if provider.PAREndpoint == "" || provider.AuthorisationEndpoint == "" {
		return AuthorisationFlow{}, errors.New(
			"cdrclient: the OpenID Provider configuration has no pushed_authorization_request_endpoint or no " +
				"authorization_endpoint")
	}

	verifier, err := codeVerifier()
	if err != nil {
		return AuthorisationFlow{}, err
	}

	flow := AuthorisationFlow{State: rand.Text(), Nonce: rand.Text(), CodeVerifier: verifier}

	requestObject, err := c.sign(c.requestObjectClaims(req, flow))
	if err != nil {
		return AuthorisationFlow{}, err
	}

	form, err := c.clientAuthentication(req.ClientID, req.Issuer)
	if err != nil {
		return AuthorisationFlow{}, err
	}

	form.Set("request", requestObject)

	resp, err := c.do(ctx, call{
		method: http.MethodPost, target: provider.PAREndpoint, route: endpointRoute(provider.PAREndpoint),
		mutual: true, contentType: formContentType, body: []byte(form.Encode()), accept: http.StatusCreated,
	})
	if err != nil {
		return AuthorisationFlow{}, err
	}

	var pushed struct {
		RequestURI string `json:"request_uri"`
	}
	if err := json.Unmarshal(resp.body, &pushed); err != nil || pushed.RequestURI == "" {
		return AuthorisationFlow{}, errors.New("cdrclient: the pushed authorisation response has no request_uri")
	}

	authorise, err := url.Parse(provider.AuthorisationEndpoint)
	if err != nil {
		return AuthorisationFlow{}, fmt.Errorf("cdrclient: the authorization_endpoint is not a URL: %w", err)
	}

	authorise.RawQuery = url.Values{"client_id": {req.ClientID}, "request_uri": {pushed.RequestURI}}.Encode()
	flow.AuthorisationURL = authorise.String()

	return flow, nil
}

func (c *Client) requestObjectClaims(req AuthorisationRequest, flow AuthorisationFlow) map[string]any {
	claims := c.jwtClaims(req.ClientID, req.Issuer)
	challenge := sha256.Sum256([]byte(flow.CodeVerifier))
	now := c.now()

	maps.Copy(claims, map[string]any{
		"client_id":             req.ClientID,
		"nbf":                   now.Unix(),
		"exp":                   now.Add(requestObjectLifetime).Unix(),
		"response_type":         "code",
		"response_mode":         "jwt",
		"redirect_uri":          req.RedirectURI,
		"scope":                 strings.Join(req.Scopes, " "),
		"state":                 flow.State,
		"nonce":                 flow.Nonce,
		"code_challenge":        base64.RawURLEncoding.EncodeToString(challenge[:]),
		"code_challenge_method": "S256",
		"claims": map[string]any{
			"sharing_duration": int64(req.SharingDuration / time.Second),
			"id_token": map[string]any{
				"acr": map[string]any{"essential": true, "values": []string{acrCDR2}},
			},
		},
	})

	return claims
}

// codeVerifier gives 43 characters of base64url, from 256 random bits.
func codeVerifier() (string, error) {
	b := make([]byte, verifierBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

// ResponseCheck is what the service kept of the flow that the response must match.
type ResponseCheck struct {
	Issuer   string
	ClientID string
	State    string
}

// AuthorisationResponse has a Code, or an Error with an optional ErrorDescription.
type AuthorisationResponse struct {
	Code             string
	Error            string
	ErrorDescription string
}

// ValidateAuthorisationResponse validates the response parameter of the redirect. Each fault of the response wraps
// ErrInvalidResponse. Other errors are failures to get the JWKS of the data holder.
func (c *Client) ValidateAuthorisationResponse(
	ctx context.Context, response string, check ResponseCheck,
) (AuthorisationResponse, error) {
	var claims struct {
		State            string `json:"state"`
		Code             string `json:"code"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}

	if err := c.verifyJWT(ctx, response, expectedJWT{issuer: check.Issuer, clientID: check.ClientID},
		ErrInvalidResponse, &claims); err != nil {
		return AuthorisationResponse{}, err
	}

	switch {
	case claims.State == "" || claims.State != check.State:
		return AuthorisationResponse{}, fmt.Errorf("%w: the state is not the state of the flow", ErrInvalidResponse)
	case claims.Code == "" && claims.Error == "":
		return AuthorisationResponse{}, fmt.Errorf("%w: it has no code and no error", ErrInvalidResponse)
	}

	return AuthorisationResponse{Code: claims.Code, Error: claims.Error, ErrorDescription: claims.ErrorDescription}, nil
}

// ResponseState gives the state of a response with no validation, so that the service can find its flow. The service
// must then validate the response with ValidateAuthorisationResponse.
func ResponseState(response string) (string, error) {
	parsed, err := jwt.ParseSigned(response, []jose.SignatureAlgorithm{jose.SignatureAlgorithm(signingAlg)})
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidResponse, err)
	}

	var claims struct {
		State string `json:"state"`
	}
	if err := parsed.UnsafeClaimsWithoutVerification(&claims); err != nil || claims.State == "" {
		return "", fmt.Errorf("%w: it has no state", ErrInvalidResponse)
	}

	return claims.State, nil
}
