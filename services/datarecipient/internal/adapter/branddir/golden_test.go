package branddir_test

import (
	"flag"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/brands"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/branddir"
)

// Golden files: the test writes the stylesheet of each preset brand to testdata/brands, and fails when the stylesheet
// is different from the file. Run the test with -update to write the files again, and review the change in the diff.
// The browser tests of the web app (web/apps/datarecipient-app) show the pages with these stylesheets.
var update = flag.Bool("update", false, "write the golden files in testdata")

func TestTheStylesOfEachPresetBrandAreTheGoldenFiles(t *testing.T) {
	dir := filepath.Join("testdata", "brands")

	var files []string

	for _, name := range brands.Names() {
		file := name + ".css"
		files = append(files, file)

		preset, err := brands.Preset(name)
		require.NoError(t, err)
		brand, err := branddir.Load(preset)
		require.NoError(t, err)

		mux := http.NewServeMux()
		brand.RegisterWebApp(mux)
		rec := get(t, mux, "/brand/styles.css")
		require.Equal(t, http.StatusOK, rec.Code)

		path := filepath.Join(dir, file)
		if *update {
			require.NoError(t, os.MkdirAll(dir, 0o750))
			require.NoError(t, os.WriteFile(path, rec.Body.Bytes(), 0o600))

			continue
		}

		want, err := fs.ReadFile(os.DirFS(dir), file)
		require.NoError(t, err, "run the test with -update to write the golden file")
		assert.Equal(t, string(want), rec.Body.String(), "run the test with -update, and review the change")
	}

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)

	for _, entry := range entries {
		if slices.Contains(files, entry.Name()) {
			continue
		}

		if *update {
			require.NoError(t, os.Remove(filepath.Join(dir, entry.Name())))
			continue
		}

		t.Errorf("testdata/brands/%s is a golden file that no test writes: run the test with -update", entry.Name())
	}
}
