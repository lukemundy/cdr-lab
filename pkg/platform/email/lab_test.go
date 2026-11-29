package email_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/branddir"
	"github.com/lukemundy/cdr-lab/pkg/platform/email"
)

// The constants are the colours of the lab brand, so that each pair of the body of an email is a pair that the design
// system checks.
func TestTheLabColoursAreTheColoursOfTheLabBrand(t *testing.T) {
	roles := labRoles(t)

	assert.Equal(t, email.LabColours{
		Page: roles["page"], Surface: roles["surface"], Border: roles["border"], Text: roles["fg"],
		Heading: roles["heading"], Muted: roles["fg-muted"], Link: roles["link"], Primary: roles["primary"],
		OnPrimary: roles["fg-on-primary"],
	}, email.Lab)
}

// labRoles resolves the references of the lab brand to the primitive tokens, and gives the hex colour of each role.
func labRoles(t *testing.T) map[string]string {
	t.Helper()

	tokens := readJSON(t, "../../../web/packages/tokens/tokens/brand/lab.json")
	primitives := readJSON(t, "../../../web/packages/tokens/tokens/primitive.json")

	colours, ok := tokens["color"].(map[string]any)
	require.True(t, ok)

	for name, member := range colours {
		value, isToken := member.(map[string]any)
		if !isToken {
			continue
		}

		if reference, isReference := value["$value"].(string); isReference {
			var target any = primitives
			for part := range strings.SplitSeq(strings.Trim(reference, "{}"), ".") {
				target = target.(map[string]any)[part]
			}

			value["$value"] = target.(map[string]any)["$value"]
			colours[name] = value
		}
	}

	data, err := json.Marshal(map[string]any{"color": colours})
	require.NoError(t, err)

	return branddir.HexColours(data)
}

func readJSON(t *testing.T, path string) map[string]any {
	t.Helper()

	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is a constant of the test
	require.NoError(t, err)

	var v map[string]any
	require.NoError(t, json.Unmarshal(data, &v))

	return v
}
