//go:build conformance

package dataholder

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// The brand name of the Registration Test software products in services/register/seed/example.json.
const recipientBrandName = "Registration Test"

// authorisationEndpoint gives the issuer with the path of the authorization_endpoint, because the suite cannot reach
// the browser base URI of the lab on the host.
func authorisationEndpoint(t *testing.T, client registeredClient) string {
	t.Helper()

	endpoint := openIDConfiguration(t, client.issuer)["authorization_endpoint"]
	require.IsType(t, "", endpoint)

	browser, err := url.Parse(endpoint.(string))
	require.NoError(t, err)

	return client.issuer + browser.Path
}

// authorisationURL pushes a valid request object, and gives the URL that the software product sends the browser to.
func (c registeredClient) authorisationURL(t *testing.T, claims map[string]any) string {
	t.Helper()

	pushed := c.push(t, claims)
	require.Equal(t, http.StatusCreated, pushed.Status, pushed.Body)

	query := url.Values{"client_id": {c.clientID}, "request_uri": {pushed.Body["request_uri"].(string)}}

	return authorisationEndpoint(t, c) + "?" + query.Encode()
}

// startFlow gives a consumer at the first page of a new flow.
func (c registeredClient) startFlow(t *testing.T) (*labtest.Browser, labtest.WebPage) {
	t.Helper()

	browser := labtest.NewBrowser(t)
	first := browser.Open(c.authorisationURL(t, c.requestObjectClaims()))
	require.Equal(t, http.StatusOK, first.Status, first.Body)

	return browser, first
}

// requireRefusedPage checks a page for a request that the data holder refuses with no redirect.
func requireRefusedPage(t *testing.T, p labtest.WebPage, status int) {
	t.Helper()
	require.Equal(t, status, p.Status, p.Body)
	assert.Contains(t, p.Header.Get("Content-Type"), "text/html")
	assert.Empty(t, p.Header.Get("Location"), "the data holder does not redirect the browser")
	assert.NotContains(t, p.Body, "<form", "the page has no form")
}

// responseClaims verifies the response JWT of a redirect to the software product with the keys of the data holder.
func (c registeredClient) responseClaims(t *testing.T, redirect labtest.WebPage) map[string]any {
	t.Helper()
	require.Equal(t, http.StatusSeeOther, redirect.Status, redirect.Body)

	location, err := url.Parse(redirect.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, registeredRedirectURI, location.Scheme+"://"+location.Host+location.Path)
	require.Len(t, location.Query(), 1, "the redirect has only the response parameter")

	return c.signedClaims(t, location.Query().Get("response"))
}

// signedClaims verifies a PS256 JWT of the data holder with the keys at its jwks_uri, and gives the claims.
func (c registeredClient) signedClaims(t *testing.T, token string) map[string]any {
	t.Helper()

	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.PS256})
	require.NoError(t, err)

	jwksURI := openIDConfiguration(t, c.issuer)["jwks_uri"]
	require.IsType(t, "", jwksURI)

	var keys jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(get(t, jwksURI.(string), http.Header{}).body, &keys))

	found := keys.Key(parsed.Headers[0].KeyID)
	require.Len(t, found, 1, "the JWKS of the data holder has the key of the JWT")

	var claims map[string]any
	require.NoError(t, parsed.Claims(found[0].Key, &claims))

	return claims
}

func (c registeredClient) requireAccessDenied(t *testing.T, redirect labtest.WebPage, state any) {
	t.Helper()

	claims := c.responseClaims(t, redirect)
	assert.Equal(t, c.issuer, claims["iss"])
	assert.Equal(t, c.clientID, claims["aud"])
	assert.Equal(t, "access_denied", claims["error"])
	assert.Equal(t, state, claims["state"])
	assert.NotContains(t, claims, "code")

	require.IsType(t, float64(0), claims["exp"])
	expires := time.Unix(int64(claims["exp"].(float64)), 0)
	assert.WithinRange(t, expires, time.Now(), time.Now().Add(10*time.Minute+time.Minute))
}

func TestTheAuthorisationEndpointGivesAPageThatAsksOnlyForTheCustomerNumber(t *testing.T) {
	client := registered(t, registrationTestProduct)

	_, first := client.startFlow(t)

	assert.Contains(t, first.Header.Get("Content-Type"), "text/html")
	assert.Contains(t, first.Body, `name="identifier"`)
	assert.Equal(t, 1, strings.Count(first.Body, `<input type="text"`), "the page asks for one value")
	assert.NotContains(t, first.Body, `type="password"`)
	assert.Contains(t, first.Body, recipientBrandName)
	assert.Contains(t, text(first), "asks for your data from "+bankName(t)+".")
	assert.Contains(t, first.Body, "does not need your password")
	assert.NotContains(t, first.Body, "<a ", "the page has no link, also not for forgotten details")
	assert.NotContains(t, first.Body, "<script", "the page works with no JavaScript")
	assert.NotContains(t, first.Body, "http", "the page loads no content from other hosts")
}

func TestThePagesOfAFlowAreNotCachedAndDoNotPermitCrossOriginRequests(t *testing.T) {
	client := registered(t, registrationTestProduct)
	browser := labtest.NewBrowser(t)

	req, err := http.NewRequestWithContext(
		t.Context(), http.MethodGet, client.authorisationURL(t, client.requestObjectClaims()), nil,
	)
	require.NoError(t, err)
	req.Header.Set("Origin", "https://app.example")

	first := browser.Do(req)

	require.Equal(t, http.StatusOK, first.Status, first.Body)
	assert.Empty(t, first.Header.Get("Access-Control-Allow-Origin"))
	assert.Contains(t, first.Header.Get("Cache-Control"), "no-store")
	assert.Equal(t, "no-referrer", first.Header.Get("Referrer-Policy"))
	assert.Contains(t, first.Header.Get("Content-Security-Policy"), "default-src 'none'")
}

func TestARequestURIStartsOneFlowOnly(t *testing.T) {
	client := registered(t, registrationTestProduct)
	target := client.authorisationURL(t, client.requestObjectClaims())

	first := labtest.NewBrowser(t).Open(target)
	second := labtest.NewBrowser(t).Open(target)

	require.Equal(t, http.StatusOK, first.Status, first.Body)
	requireRefusedPage(t, second, http.StatusBadRequest)
}

func TestTheAuthorisationEndpointRefusesARequestThatItCannotTrustWithNoRedirect(t *testing.T) {
	client := registered(t, registrationTestProduct)
	other := registered(t, minimalProduct)
	endpoint := authorisationEndpoint(t, client)

	tests := map[string]struct {
		query  func() url.Values
		status int
	}{
		"request_uri that the data holder does not know": {
			query: func() url.Values {
				return url.Values{"client_id": {client.clientID}, "request_uri": {requestURIPrefix + "unknown"}}
			},
			status: http.StatusBadRequest,
		},
		"request parameter": {
			query: func() url.Values {
				object := client.signRequestObject(t, client.requestObjectClaims())
				return url.Values{"client_id": {client.clientID}, "request": {object}}
			},
			status: http.StatusBadRequest,
		},
		"request_uri of a different software product": {
			query: func() url.Values {
				pushed := client.push(t, client.requestObjectClaims())
				require.Equal(t, http.StatusCreated, pushed.Status, pushed.Body)

				return url.Values{
					"client_id":   {other.clientID},
					"request_uri": {pushed.Body["request_uri"].(string)},
				}
			},
			status: http.StatusUnauthorized,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			refused := labtest.NewBrowser(t).Open(endpoint + "?" + tt.query().Encode())

			requireRefusedPage(t, refused, tt.status)
		})
	}
}

func TestACancelOnEachPageGivesTheSoftwareProductASignedAccessDeniedResponse(t *testing.T) {
	client := registered(t, registrationTestProduct)

	t.Run("customer number page", func(t *testing.T) {
		claims := client.requestObjectClaims()
		browser := labtest.NewBrowser(t)
		first := browser.Open(client.authorisationURL(t, claims))

		cancelled := browser.Submit(first, "cancel", nil)

		client.requireAccessDenied(t, cancelled, claims["state"])
	})

	t.Run("page after the customer number", func(t *testing.T) {
		claims := client.requestObjectClaims()
		browser := labtest.NewBrowser(t)
		first := browser.Open(client.authorisationURL(t, claims))
		second := browser.Submit(first, "continue", url.Values{"identifier": {"00000000"}})
		require.Equal(t, http.StatusOK, second.Status, second.Body)

		cancelled := browser.Submit(second, "cancel", nil)

		client.requireAccessDenied(t, cancelled, claims["state"])
	})
}

func TestAFlowThatEndedDoesNotContinue(t *testing.T) {
	client := registered(t, registrationTestProduct)
	browser, first := client.startFlow(t)
	browser.Submit(first, "cancel", nil)

	again := browser.Submit(first, "cancel", nil)

	requireRefusedPage(t, again, http.StatusBadRequest)
}

func TestAFormWithoutItsProtectionAgainstCrossSiteRequestForgeryIsRefused(t *testing.T) {
	client := registered(t, registrationTestProduct)

	t.Run("no form token", func(t *testing.T) {
		browser, first := client.startFlow(t)
		target, _ := first.Form(t)

		refused := browser.Post(target, url.Values{"action": {"cancel"}})

		assert.Equal(t, http.StatusForbidden, refused.Status, refused.Body)
		assert.Empty(t, refused.Header.Get("Location"))
	})

	t.Run("form from a different browser", func(t *testing.T) {
		_, first := client.startFlow(t)
		target, token := first.Form(t)

		refused := labtest.NewBrowser(t).Post(target, url.Values{"csrf_token": {token}, "action": {"cancel"}})

		assert.Equal(t, http.StatusForbidden, refused.Status, refused.Body)
		assert.Empty(t, refused.Header.Get("Location"))
	})

	t.Run("the flow continues for the browser that started it", func(t *testing.T) {
		browser, first := client.startFlow(t)
		target, _ := first.Form(t)
		browser.Post(target, url.Values{"action": {"cancel"}})

		cancelled := browser.Submit(first, "cancel", nil)

		assert.Equal(t, http.StatusSeeOther, cancelled.Status, cancelled.Body)
	})
}
