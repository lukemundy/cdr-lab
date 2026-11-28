package banklogo_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banklogo"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>`

func bank(t *testing.T, handler http.HandlerFunc) (*httptest.Server, banklogo.Source) {
	t.Helper()

	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	return server, banklogo.Source{Client: banklogo.NewClient(server.Client().Transport)}
}

// Verifies: DR-0721
func TestTheSourceGivesTheMediaTypeAndTheBodyOfTheLogo(t *testing.T) {
	server, source := bank(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte(svg))
	})

	mediaType, data, err := source.Logo(t.Context(), server.URL+"/brand/logo.svg")

	require.NoError(t, err)
	assert.Equal(t, "image/svg+xml", mediaType)
	assert.Equal(t, svg, string(data))
}

// Verifies: DR-0723
func TestTheSourceReadsOneByteMoreThanTheLimitOfALogo(t *testing.T) {
	server, source := bank(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 2*app.MaxLogoBytes)))
	})

	_, data, err := source.Logo(t.Context(), server.URL+"/brand/logo.svg")

	require.NoError(t, err)
	assert.Len(t, data, app.MaxLogoBytes+1)
}

func TestTheSourceRefusesARedirectAStatusThatIsNotOKAndAURLThatIsNotHTTPS(t *testing.T) {
	server, source := bank(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/brand/logo.svg", http.StatusFound)
			return
		}

		http.NotFound(w, r)
	})

	for name, uri := range map[string]string{
		"a redirect": server.URL + "/redirect",
		"not found":  server.URL + "/missing.svg",
		"not https":  strings.Replace(server.URL, "https://", "http://", 1) + "/brand/logo.svg",
		"not a URL":  "logo.svg",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := source.Logo(t.Context(), uri)

			require.Error(t, err)
		})
	}
}
