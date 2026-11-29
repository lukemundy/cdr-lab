package cdrclient_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
)

const revocationPath = "/arrangements/revoke"

func (p *participants) revocation() cdrclient.Revocation {
	return cdrclient.Revocation{Issuer: p.bankIssuer(), ClientID: clientID, CDRArrangementID: arrangementID}
}

// Verifies: CDRC-0088, CDRC-0089
func TestTheLibraryRevokesAnArrangementWithTheClientAssertionAndTheArrangementID(t *testing.T) {
	p := newParticipants(t)

	err := p.client().RevokeArrangement(t.Context(), p.revocation())
	require.NoError(t, err)

	requests := p.received(http.MethodPost, revocationPath)
	require.Len(t, requests, 1)
	require.Len(t, requests[0].clientCertificates, 1)
	assert.Equal(t, "application/x-www-form-urlencoded", requests[0].header.Get("Content-Type"))

	form := p.form(http.MethodPost, revocationPath)
	for name, want := range map[string]string{
		"cdr_arrangement_id": arrangementID, "client_id": clientID,
		"client_assertion_type": "urn:ietf:params:oauth:client-assertion-type:jwt-bearer",
	} {
		assert.Equal(t, want, form.Get(name), name)
	}

	claims, _ := p.claims(form.Get("client_assertion"))
	assert.Equal(t, clientID, claims["iss"])
	assert.Equal(t, clientID, claims["sub"])
	assert.Equal(t, p.bankIssuer(), claims["aud"])
}

// Verifies: CDRC-0089
func TestA422FromTheRevocationEndpointIsAnArrangementThatIsNotValid(t *testing.T) {
	p := newParticipants(t)
	p.handle("POST "+revocationPath, jsonHandler(http.StatusUnprocessableEntity, map[string]any{
		"errors": []map[string]any{{"code": "urn:au-cds:error:cds-all:Authorisation/InvalidArrangement"}},
	}))

	err := p.client().RevokeArrangement(t.Context(), p.revocation())

	require.ErrorIs(t, err, cdrclient.ErrArrangementNotValid)
}

// Verifies: CDRC-0089
func TestEachOtherResponseOfTheRevocationEndpointIsAnError(t *testing.T) {
	statuses := []int{http.StatusOK, http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError}
	for _, status := range statuses {
		t.Run(http.StatusText(status), func(t *testing.T) {
			p := newParticipants(t)
			p.handle("POST "+revocationPath, jsonHandler(status, map[string]any{}))

			err := p.client().RevokeArrangement(t.Context(), p.revocation())

			require.Error(t, err)
			require.NotErrorIs(t, err, cdrclient.ErrArrangementNotValid)

			var responseErr *cdrclient.ResponseError
			require.ErrorAs(t, err, &responseErr)
			assert.Equal(t, status, responseErr.Status)
		})
	}
}

// Verifies: CDRC-0088
func TestARevocationNeedsTheRevocationEndpointInTheConfiguration(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET /bank/.well-known/openid-configuration", jsonHandler(http.StatusOK, map[string]any{
		"issuer": p.bankIssuer(), "token_endpoint": p.secure.URL + "/token",
	}))

	err := p.client().RevokeArrangement(t.Context(), p.revocation())

	require.ErrorContains(t, err, "cdr_arrangement_revocation_endpoint")
	assert.Empty(t, p.received(http.MethodPost, revocationPath))
}
