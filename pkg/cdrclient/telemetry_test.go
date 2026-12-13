package cdrclient_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
)

// Verifies: CDRC-0088, CDRC-0091, CDRC-0100, CDRC-0101, CDRC-0102
func TestEachCallHasAClientSpanWithTheRouteAndTheInteractionIDAndNoSecretValue(t *testing.T) {
	p := newParticipants(t)
	p.pages(2)
	c := p.client()

	_, err := c.DataHolderBrands(t.Context())
	require.NoError(t, err)
	_, err = c.DataRecipients(t.Context())
	require.NoError(t, err)
	_, err = c.RegisterWith(t.Context(), p.bankIssuer(), redirectURIs)
	require.NoError(t, err)
	flow, err := c.PushAuthorisationRequest(t.Context(), p.authorisationRequest())
	require.NoError(t, err)
	_, err = c.ValidateAuthorisationResponse(
		t.Context(),
		p.bankJWT(p.bankKeys[0], p.responseClaims()),
		p.responseCheck(),
	)
	require.NoError(t, err)
	_, err = c.ExchangeCode(t.Context(), p.codeExchange())
	require.NoError(t, err)
	_, err = c.RefreshTokens(t.Context(), p.refresh())
	require.NoError(t, err)
	require.NoError(t, c.RevokeArrangement(t.Context(), p.revocation()))

	req := p.resourceRequest()
	req.Customer = customer()
	_, err = collect(t, c, req)
	require.NoError(t, err)

	secrets := []string{
		registerToken, ssaValue, clientID, "page-size", "client_assertion", "eyJ", requestURI, flow.State, flow.Nonce,
		flow.CodeVerifier, flowCode, flowVerifier, accessToken, refreshToken, arrangementID, bankAccountID,
		"oldest-time", customerIP, customerAgent, "en-AU",
		p.received(http.MethodGet, transactionsPath)[0].header.Get("x-cds-client-headers"),
	}

	var names []string

	for _, span := range p.spans.Ended() {
		attrs := map[attribute.Key]attribute.Value{}
		for _, a := range span.Attributes() {
			attrs[a.Key] = a.Value
		}

		names = append(names, span.Name())
		route := attrs["http.route"].AsString()
		assert.Equal(t, strings.SplitN(span.Name(), " ", 2)[1], route)
		assert.True(t, strings.HasSuffix(attrs["url.full"].AsString(), route), span.Name())
		assert.NotZero(t, attrs["http.response.status_code"].AsInt64(), span.Name())

		ids := attrs["http.request.header.x-fapi-interaction-id"].AsStringSlice()
		require.Len(t, ids, 1, span.Name())
		_, err := uuid.Parse(ids[0])
		require.NoError(t, err, span.Name())

		for _, a := range span.Attributes() {
			for _, secret := range secrets {
				assert.NotContains(t, a.Value.String(), secret, "%s: %s", span.Name(), a.Key)
			}
		}
	}

	ssa := "/cdr-register/v1/{industry}/data-recipients/brands/{dataRecipientBrandId}" +
		"/software-products/{softwareProductId}/ssa"
	assert.ElementsMatch(t, []string{
		"GET /idp/.well-known/openid-configuration",
		"POST /idp/connect/token",
		"GET /cdr-register/v1/{industry}/data-holders/brands",
		"GET /cdr-register/v1/{industry}/data-recipients",
		"GET /bank/.well-known/openid-configuration",
		"GET " + ssa,
		"POST /register",
		"POST /par",
		"GET /bank/jwks",
		"POST /token",
		"POST /token",
		"POST " + revocationPath,
		"GET " + transactionsRoute,
		"GET " + transactionsRoute,
	}, names)

	for _, span := range p.spans.Ended() {
		if span.Name() != "GET "+transactionsRoute {
			continue
		}

		for _, a := range span.Attributes() {
			if a.Key == "http.request.header.x-v" {
				assert.Equal(t, []string{"2"}, a.Value.AsStringSlice())
			}
		}
	}

	// The data holder receives the same interaction ID as the span.
	registration := p.received(http.MethodPost, "/register")[0]
	for _, span := range p.spans.Ended() {
		if span.Name() == "POST /register" {
			for _, a := range span.Attributes() {
				if a.Key == "http.request.header.x-fapi-interaction-id" {
					assert.Equal(t, registration.header.Get("x-fapi-interaction-id"), a.Value.AsStringSlice()[0])
				}
			}
		}
	}
}
