package cdrclient_test

import (
	"crypto/rand"
	"crypto/rsa"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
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

// Verifies: CDRC-0104
func TestTheLibraryGivesTheRecipientBaseURIOfANewSSA(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+ssaPath, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, signedSSA(t, map[string]any{"recipient_base_uri": "https://sorrel:8581"}))
	})
	c := p.client()

	first, err := c.RecipientBaseURI(t.Context())
	require.NoError(t, err)
	_, err = c.RecipientBaseURI(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "https://sorrel:8581", first)
	assert.Len(t, p.received(http.MethodGet, ssaPath), 2)
}

func TestTheLibraryRefusesAnSSAWithNoRecipientBaseURI(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+ssaPath, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, signedSSA(t, map[string]any{"software_id": softwareProductID}))
	})

	_, err := p.client().RecipientBaseURI(t.Context())

	require.ErrorContains(t, err, "recipient_base_uri")
}

// Verifies: CDRC-0103
func TestTheLibraryGivesTheAuthDetailsOfEachDataHolderBrand(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+brandsPath, jsonHandler(http.StatusOK, map[string]any{
		"data": []any{map[string]any{
			"dataHolderBrandId": "first",
			"authDetails": []any{map[string]any{
				"registerUType": "SIGNED-JWT", "jwksEndpoint": "https://wattle-bank:8181/jwks",
			}},
		}},
		"links": map[string]any{},
	}))

	brands, err := p.client().DataHolderBrands(t.Context())

	require.NoError(t, err)
	require.Len(t, brands, 1)
	assert.Equal(t, []cdrclient.AuthDetail{{
		RegisterUType: "SIGNED-JWT", JWKSEndpoint: "https://wattle-bank:8181/jwks",
	}}, brands[0].AuthDetails)
}

const ssaPath = "/cdr-register/v1/all/data-recipients/brands/" + recipientBrandID + "/software-products/" +
	softwareProductID + "/ssa"

func signedSSA(t *testing.T, claims map[string]any) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.PS256, Key: key}, nil)
	require.NoError(t, err)

	ssa, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(t, err)

	return ssa
}
