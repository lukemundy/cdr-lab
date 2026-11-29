package webapp_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/openapi"
	"github.com/lukemundy/cdr-lab/pkg/platform/httproute"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
)

const host = "localhost:8585"

var ui = fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>Sorrel</title>")}}

func loadSpec(t *testing.T) *openapi.Spec {
	t.Helper()

	data, err := os.ReadFile("openapi.yaml")
	require.NoError(t, err)

	spec, err := openapi.Load(data, "")
	require.NoError(t, err)

	return spec
}

func send(t *testing.T, ports webapp.Ports, method, path string) (*http.Request, *httptest.ResponseRecorder) {
	t.Helper()

	mux := http.NewServeMux()
	require.NoError(t, webapp.Register(mux, ui, []string{host}, ports))

	req := httptest.NewRequestWithContext(t.Context(), method, "https://"+host+path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	return req, rec
}

// serve validates each response of an operation of the API against the OpenAPI document.
func serve(t *testing.T, ports webapp.Ports, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	req, rec := send(t, ports, method, path)

	if strings.HasPrefix(path, "/api/") {
		resp := rec.Result()
		resp.Request = req
		require.NoError(t, loadSpec(t).ValidateResponse(resp))
		require.NoError(t, resp.Body.Close())
	}

	return rec
}

// Verifies: DR-0201
func TestTheDocumentClosesEachObjectSchema(t *testing.T) {
	assert.NoError(t, loadSpec(t).CheckClosed())
}

// Verifies: DR-0220, DR-1206
func TestTheBrandGivesTheBrandNameThePhotosAndTheContactAddress(t *testing.T) {
	rec := serve(t, webapp.Ports{
		BrandName: "Sorrel", BrandPhotos: []string{"access.webp", "hero.webp"}, ContactEmail: "cdr@sorrel.test",
	}, http.MethodGet, "/api/brand")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t,
		`{"brandName": "Sorrel", "photos": ["access.webp", "hero.webp"], "contactEmail": "cdr@sorrel.test"}`,
		rec.Body.String())
}

// The app then shows no broken image for a brand with no photos.
func TestABrandWithNoPhotosGivesAnEmptyList(t *testing.T) {
	ports := webapp.Ports{BrandName: "Sorrel", ContactEmail: "cdr@sorrel.test"}
	rec := serve(t, ports, http.MethodGet, "/api/brand")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), `"photos":[]`)
}

// Verifies: DR-0208
func TestEachPathOutsideTheAPIGivesTheHTMLPageWithTheHeadersOfAWebUI(t *testing.T) {
	for _, path := range []string{"/", "/sign-up"} {
		rec := serve(t, webapp.Ports{}, http.MethodGet, path)

		require.Equal(t, http.StatusOK, rec.Code, path)
		assert.Contains(t, rec.Body.String(), "<title>Sorrel</title>", path)
		assert.NotEmpty(t, rec.Header().Get("Content-Security-Policy"), path)
	}
}

// Verifies: DR-0208
func TestAnUnknownAPIPathIsNotFoundAndNamesTheWebApp(t *testing.T) {
	_, rec := send(t, webapp.Ports{}, http.MethodGet, "/api/members")

	require.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "web app API operation")
}

func TestTheWebAppServesTheFilesOfTheBrand(t *testing.T) {
	ports := webapp.Ports{BrandFiles: func(routes *httproute.Routes) {
		routes.Handle("GET /brand/styles.css", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(":root:root {}"))
		}))
	}}

	rec := serve(t, ports, http.MethodGet, "/brand/styles.css")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, ":root:root {}", rec.Body.String())
}

// Verifies: DR-0206
func TestTheWebAppNeedsItsAllowedHosts(t *testing.T) {
	err := webapp.Register(http.NewServeMux(), ui, nil, webapp.Ports{})

	assert.ErrorContains(t, err, "WEB_APP_ALLOWED_HOSTS")
}

func TestAPlainGoBuildHasNoBuildOfTheUI(t *testing.T) {
	err := webapp.Register(http.NewServeMux(), fstest.MapFS{".gitkeep": {}}, []string{host}, webapp.Ports{})

	assert.ErrorContains(t, err, "index.html")
}
