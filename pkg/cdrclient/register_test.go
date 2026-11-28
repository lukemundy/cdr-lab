package cdrclient_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const brandsPath = "/cdr-register/v1/all/data-holders/brands"

// Verifies: CDRC-0030, CDRC-0031
func TestTheLibraryUsesARegisterTokenUntil30SecondsBeforeItExpires(t *testing.T) {
	p := newParticipants(t)
	c := p.client()
	tokens := func() int { return len(p.received(http.MethodPost, "/idp/connect/token")) }

	_, err := c.DataHolderBrands(t.Context())
	require.NoError(t, err)

	form, err := url.ParseQuery(string(p.received(http.MethodPost, "/idp/connect/token")[0].body))
	require.NoError(t, err)
	assert.Equal(t, "client_credentials", form.Get("grant_type"))
	assert.Equal(t, "cdr-register:read", form.Get("scope"))
	assert.Equal(t, softwareProductID, form.Get("client_id"))

	// The token has expires_in 300.
	p.clock.advance(269 * time.Second)

	_, err = c.DataHolderBrands(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, tokens())

	p.clock.advance(2 * time.Second)

	_, err = c.DataHolderBrands(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 2, tokens())
}

// Verifies: CDRC-0032
func TestTheLibraryGetsTheSSAWithVersion4AndTheIndustryAll(t *testing.T) {
	p := newParticipants(t)

	ssa, err := p.client().SoftwareStatement(t.Context())

	require.NoError(t, err)
	assert.Equal(t, ssaValue, ssa)

	requests := p.received(http.MethodGet, "/cdr-register/v1/all/data-recipients/brands/"+recipientBrandID+
		"/software-products/"+softwareProductID+"/ssa")
	require.Len(t, requests, 1)
	assert.Equal(t, "4", requests[0].header.Get("x-v"))
	assert.Equal(t, "Bearer "+registerToken, requests[0].header.Get("Authorization"))
}

// Verifies: CDRC-0033
func TestTheLibraryGetsEachPageOfTheDataHolderBrands(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+brandsPath, func(w http.ResponseWriter, r *http.Request) {
		brand := map[string]any{"dataHolderBrandId": "first", "industries": []string{"banking"}}
		links := map[string]any{"next": p.secure.URL + brandsPath + "?page=2&page-size=1000"}

		if r.URL.Query().Get("page") == "2" {
			brand["dataHolderBrandId"], links = "second", map[string]any{}
		}

		jsonHandler(http.StatusOK, map[string]any{"data": []any{brand}, "links": links})(w, r)
	})

	brands, err := p.client().DataHolderBrands(t.Context())

	require.NoError(t, err)
	require.Len(t, brands, 2)
	assert.Equal(t, "first", brands[0].DataHolderBrandID)
	assert.Equal(t, "second", brands[1].DataHolderBrandID)
	assert.Equal(t, []string{"banking"}, brands[0].Industries)

	requests := p.received(http.MethodGet, brandsPath)
	require.Len(t, requests, 2)
	assert.Equal(t, "page-size=1000", requests[0].query)
	assert.Equal(t, "3", requests[0].header.Get("x-v"))
	assert.Equal(t, "Bearer "+registerToken, requests[0].header.Get("Authorization"))
}

func TestTheLibraryRefusesANextLinkToADifferentHost(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+brandsPath, jsonHandler(http.StatusOK, map[string]any{
		"data": []any{}, "links": map[string]any{"next": "https://elsewhere.test" + brandsPath + "?page=2"},
	}))

	_, err := p.client().DataHolderBrands(t.Context())

	require.ErrorContains(t, err, "next link")
}

// Verifies: CDRC-0034
func TestTheLibraryGetsTheDataRecipientsWithVersion4AndNoAuthentication(t *testing.T) {
	p := newParticipants(t)

	recipients, err := p.client().DataRecipients(t.Context())

	require.NoError(t, err)
	require.Len(t, recipients, 1)
	assert.Equal(t, "ADR-SRL-0001", recipients[0].AccreditationNumber)
	assert.Equal(t, recipientBrandID, recipients[0].DataRecipientBrands[0].DataRecipientBrandID)

	requests := p.received(http.MethodGet, "/cdr-register/v1/all/data-recipients")
	require.Len(t, requests, 1)
	assert.Equal(t, "4", requests[0].header.Get("x-v"))
	assert.Empty(t, requests[0].header.Get("Authorization"))
	assert.Empty(t, p.received(http.MethodPost, "/idp/connect/token"))
}
