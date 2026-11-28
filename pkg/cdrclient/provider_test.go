package cdrclient_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const bankDiscovery = "/bank/.well-known/openid-configuration"

// Verifies: CDRC-0020, CDRC-0022
func TestTheLibraryGetsEachEndpointFromTheConfiguration(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+bankDiscovery, jsonHandler(http.StatusOK, map[string]any{
		"issuer": p.bankIssuer(), "registration_endpoint": p.secure.URL + "/dcr/clients",
	}))
	p.handle("POST /dcr/clients", jsonHandler(http.StatusCreated, map[string]any{"client_id": clientID}))

	id, err := p.client().RegisterWith(t.Context(), p.bankIssuer(), []string{"https://localhost:8585/connect/callback"})

	require.NoError(t, err)
	assert.Equal(t, clientID, id)
	assert.Len(t, p.received(http.MethodGet, bankDiscovery), 1)
	assert.Empty(t, p.received(http.MethodPost, "/register"))
}

// Verifies: CDRC-0021
func TestTheLibraryRefusesAConfigurationWithADifferentIssuer(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+bankDiscovery, jsonHandler(http.StatusOK, map[string]any{
		"issuer": "https://other-bank.test", "registration_endpoint": p.secure.URL + "/register",
	}))

	_, err := p.client().RegisterWith(t.Context(), p.bankIssuer(), []string{"https://localhost:8585/connect/callback"})

	require.ErrorContains(t, err, "different issuer")
	assert.Empty(t, p.received(http.MethodPost, "/register"))
}

// Verifies: CDRC-0023
func TestTheLibraryKeepsTheConfigurationFor5MinutesAndGetsItOneTimeEach10SecondsAtMost(t *testing.T) {
	p := newParticipants(t)
	c := p.client()
	redirects := []string{"https://localhost:8585/connect/callback"}
	discoveries := func() int { return len(p.received(http.MethodGet, bankDiscovery)) }

	_, err := c.RegisterWith(t.Context(), p.bankIssuer(), redirects)
	require.NoError(t, err)
	p.clock.advance(4 * time.Minute)
	_, err = c.RegisterWith(t.Context(), p.bankIssuer(), redirects)
	require.NoError(t, err)
	assert.Equal(t, 1, discoveries(), "a copy of less than 5 minutes")

	p.clock.advance(2 * time.Minute)
	p.handle("GET "+bankDiscovery, jsonHandler(http.StatusServiceUnavailable, map[string]any{}))
	_, err = c.RegisterWith(t.Context(), p.bankIssuer(), redirects)
	require.Error(t, err)
	assert.Equal(t, 2, discoveries(), "a copy of more than 5 minutes")

	p.clock.advance(5 * time.Second)
	_, err = c.RegisterWith(t.Context(), p.bankIssuer(), redirects)
	require.Error(t, err)
	assert.Equal(t, 2, discoveries(), "a second fetch within 10 seconds")

	p.clock.advance(6 * time.Second)
	p.handle("GET "+bankDiscovery, p.defaultHandlers()["GET "+bankDiscovery])
	_, err = c.RegisterWith(t.Context(), p.bankIssuer(), redirects)
	require.NoError(t, err)
	assert.Equal(t, 3, discoveries(), "a fetch after 10 seconds")
}
