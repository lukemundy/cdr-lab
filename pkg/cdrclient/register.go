package cdrclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

const (
	registerIssuerPath = "/idp"
	registerScope      = "cdr-register:read"
	tokenMargin        = 30 * time.Second

	ssaRoute = "/cdr-register/v1/{industry}/data-recipients/brands/{dataRecipientBrandId}" +
		"/software-products/{softwareProductId}/ssa"
	brandsPath      = "/cdr-register/v1/all/data-holders/brands"
	brandsRoute     = "/cdr-register/v1/{industry}/data-holders/brands"
	brandsPageSize  = "1000"
	recipientsPath  = "/cdr-register/v1/all/data-recipients"
	recipientsRoute = "/cdr-register/v1/{industry}/data-recipients"
)

type DataHolderBrand struct {
	DataHolderBrandID string         `json:"dataHolderBrandId"`
	BrandName         string         `json:"brandName"`
	Industries        []string       `json:"industries"`
	LogoURI           string         `json:"logoUri"`
	Status            string         `json:"status"`
	EndpointDetail    EndpointDetail `json:"endpointDetail"`
	AuthDetails       []AuthDetail   `json:"authDetails"`
}

// AuthDetail is a way in which the brand authenticates, for example with a self-signed JWT when it calls the CDR
// Arrangement Revocation endpoint of a software product.
type AuthDetail struct {
	RegisterUType string `json:"registerUType"`
	JWKSEndpoint  string `json:"jwksEndpoint"`
}

type EndpointDetail struct {
	// InfosecBaseURI is the issuer of the authorisation server of the brand.
	InfosecBaseURI  string `json:"infosecBaseUri"`
	ResourceBaseURI string `json:"resourceBaseUri"`
}

// DataRecipient is a legal entity of Get Data Recipients.
type DataRecipient struct {
	LegalEntityID       string               `json:"legalEntityId"`
	LegalEntityName     string               `json:"legalEntityName"`
	AccreditationNumber string               `json:"accreditationNumber"`
	AccreditationLevel  string               `json:"accreditationLevel"`
	Status              string               `json:"status"`
	DataRecipientBrands []DataRecipientBrand `json:"dataRecipientBrands"`
}

type DataRecipientBrand struct {
	DataRecipientBrandID string            `json:"dataRecipientBrandId"`
	BrandName            string            `json:"brandName"`
	Status               string            `json:"status"`
	SoftwareProducts     []SoftwareProduct `json:"softwareProducts"`
}

type SoftwareProduct struct {
	SoftwareProductID string `json:"softwareProductId"`
	Status            string `json:"status"`
}

type registerToken struct {
	value   string
	expires time.Time
}

func (c *Client) registerAccessToken(ctx context.Context) (string, error) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	if c.token.value != "" && c.now().Before(c.token.expires.Add(-tokenMargin)) {
		return c.token.value, nil
	}

	issuer := c.cfg.RegisterPublicBaseURI + registerIssuerPath

	provider, err := c.provider(ctx, issuer)
	if err != nil {
		return "", err
	}

	form, err := c.clientAuthentication(c.cfg.SoftwareProductID, issuer)
	if err != nil {
		return "", err
	}

	form.Set("grant_type", "client_credentials")
	form.Set("scope", registerScope)

	requested := c.now()

	resp, err := c.do(ctx, call{
		method: http.MethodPost, target: provider.TokenEndpoint, route: endpointRoute(provider.TokenEndpoint),
		mutual: true, contentType: formContentType, body: []byte(form.Encode()),
		accept: http.StatusOK,
	})
	if err != nil {
		return "", err
	}

	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(resp.body, &token); err != nil || token.AccessToken == "" || token.ExpiresIn <= 0 {
		return "", errors.New("cdrclient: the Register token response has no access_token or no expires_in")
	}

	c.token = registerToken{
		value:   token.AccessToken,
		expires: requested.Add(time.Duration(token.ExpiresIn) * time.Second),
	}

	return c.token.value, nil
}

func (c *Client) softwareStatement(ctx context.Context) (string, error) {
	token, err := c.registerAccessToken(ctx)
	if err != nil {
		return "", err
	}

	target := c.cfg.RegisterSecureBaseURI + "/cdr-register/v1/all/data-recipients/brands/" +
		url.PathEscape(c.cfg.DataRecipientBrandID) + "/software-products/" +
		url.PathEscape(c.cfg.SoftwareProductID) + "/ssa"

	resp, err := c.do(ctx, call{
		method: http.MethodGet, target: target, route: ssaRoute, mutual: true, version: "4", bearer: token,
		accept: http.StatusOK,
	})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(resp.body)), nil
}

// RecipientBaseURI gets a new SSA and gives its recipient_base_uri. It does not check the signature of the SSA,
// because the SSA comes from the Register on the mTLS connection.
func (c *Client) RecipientBaseURI(ctx context.Context) (string, error) {
	ssa, err := c.softwareStatement(ctx)
	if err != nil {
		return "", err
	}

	parsed, err := jwt.ParseSigned(ssa, []jose.SignatureAlgorithm{jose.PS256})
	if err != nil {
		return "", fmt.Errorf("cdrclient: the SSA is not a signed JWT: %w", err)
	}

	var claims struct {
		RecipientBaseURI string `json:"recipient_base_uri"`
	}
	if err := parsed.UnsafeClaimsWithoutVerification(&claims); err != nil || claims.RecipientBaseURI == "" {
		return "", errors.New("cdrclient: the SSA has no recipient_base_uri")
	}

	return claims.RecipientBaseURI, nil
}

func (c *Client) DataHolderBrands(ctx context.Context) ([]DataHolderBrand, error) {
	token, err := c.registerAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	base := c.cfg.RegisterSecureBaseURI + brandsPath
	target := base + "?" + url.Values{"page-size": {brandsPageSize}}.Encode()

	var brands []DataHolderBrand

	for target != "" {
		resp, err := c.do(ctx, call{
			method: http.MethodGet, target: target, route: brandsRoute, mutual: true, version: "3", bearer: token,
			accept: http.StatusOK,
		})
		if err != nil {
			return nil, err
		}

		var page struct {
			Data  []DataHolderBrand `json:"data"`
			Links struct {
				Next string `json:"next"`
			} `json:"links"`
		}
		if err := json.Unmarshal(resp.body, &page); err != nil {
			return nil, fmt.Errorf("cdrclient: Get Data Holder Brands: %w", err)
		}

		brands = append(brands, page.Data...)

		if target, err = nextPage(base, page.Links.Next); err != nil {
			return nil, err
		}
	}

	return brands, nil
}

// nextPage refuses a next link that is not on the path of the first request, because the link could take the
// token to a different host.
func nextPage(base, next string) (string, error) {
	if next == "" {
		return "", nil
	}

	u, err := url.Parse(next)
	if err != nil || u.Scheme+"://"+u.Host+u.Path != base {
		return "", errors.New("cdrclient: the next link is not on the base URI of the first request")
	}

	return next, nil
}

func (c *Client) DataRecipients(ctx context.Context) ([]DataRecipient, error) {
	resp, err := c.do(ctx, call{
		method: http.MethodGet, target: c.cfg.RegisterPublicBaseURI + recipientsPath, route: recipientsRoute,
		version: "4", accept: http.StatusOK,
	})
	if err != nil {
		return nil, err
	}

	var body struct {
		Data []DataRecipient `json:"data"`
	}
	if err := json.Unmarshal(resp.body, &body); err != nil {
		return nil, fmt.Errorf("cdrclient: Get Data Recipients: %w", err)
	}

	return body.Data, nil
}

// endpointRoute is the path of an endpoint from a configuration, which has no identifier.
func endpointRoute(target string) string {
	u, err := url.Parse(target)
	if err != nil {
		return "/"
	}

	return u.Path
}
