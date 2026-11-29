//go:build conformance

// Package datarecipient tests the default preset brand of the data recipient. It acts as no software product, and as
// one test data holder brand for the notices that no real bank sends (CONF-0072).
package datarecipient

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

// softwareProduct has the fields of the Register record of the software product that the tests compare.
type softwareProduct struct {
	SoftwareProductID   string   `json:"softwareProductId"`
	Status              string   `json:"status"`
	RedirectURIs        []string `json:"redirectUris"`
	JWKSURI             string   `json:"jwksUri"`
	SectorIdentifierURI string   `json:"sectorIdentifierUri"`
	RecipientBaseURI    string   `json:"recipientBaseUri"`
}

// registeredSoftwareProduct gets the software product of the settings from the operator interface of the Register,
// because no public API of the Register gives its URIs.
func registeredSoftwareProduct(t *testing.T) softwareProduct {
	t.Helper()

	var record struct {
		Brands []struct {
			SoftwareProducts []softwareProduct `json:"softwareProducts"`
		} `json:"dataRecipientBrands"`
	}
	labtest.ReadDataRecipient(t, labtest.Env(t, "DATARECIPIENT_LEGAL_ENTITY_ID"), &record)

	id := labtest.Env(t, "DATARECIPIENT_SOFTWARE_PRODUCT_ID")

	for _, brand := range record.Brands {
		for _, product := range brand.SoftwareProducts {
			if product.SoftwareProductID == id {
				return product
			}
		}
	}

	t.Fatalf("the Register record of the data recipient has no software product %s", id)

	return softwareProduct{}
}

// webApp sends the requests of the browser of a member to the web app listener on the network of the deployment,
// with the Host of the redirect URI, as a browser on the host sends them.
type webApp struct {
	t       *testing.T
	browser *labtest.Browser
	baseURI string
	host    string
}

func newWebApp(t *testing.T, browser *labtest.Browser, product softwareProduct) webApp {
	t.Helper()

	require.Len(t, product.RedirectURIs, 1, "the software product has one redirect URI")
	redirect, err := url.Parse(product.RedirectURIs[0])
	require.NoError(t, err)

	return webApp{t: t, browser: browser, baseURI: labtest.Env(t, "DATARECIPIENT_WEB_APP_URL"), host: redirect.Host}
}

func (w webApp) call(method, path string, body any) labtest.WebPage {
	w.t.Helper()

	var encoded []byte

	if body != nil {
		var err error

		encoded, err = json.Marshal(body)
		require.NoError(w.t, err)
	}

	req, err := http.NewRequestWithContext(w.t.Context(), method, w.baseURI+path, bytes.NewReader(encoded))
	require.NoError(w.t, err)
	req.Host = w.host

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return w.browser.Do(req)
}

func (w webApp) callFor(method, path string, body any, status int, reply any) {
	w.t.Helper()

	page := w.call(method, path, body)
	require.Equal(w.t, status, page.Status, "%s %s: %s", method, path, page.Body)

	if reply != nil {
		require.NoError(w.t, json.Unmarshal([]byte(page.Body), reply), page.Body)
	}
}
