package root

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

// Verifies: REG-1542
func TestTheRegisterOfTheLabResolvesTheHost(t *testing.T) {
	data, err := os.ReadFile("../../../../compose.yaml")
	require.NoError(t, err)

	var compose struct {
		Services map[string]struct {
			ExtraHosts []string `yaml:"extra_hosts"`
		} `yaml:"services"`
	}
	require.NoError(t, yaml.Unmarshal(data, &compose))

	assert.Contains(t, compose.Services["register"].ExtraHosts, "host.docker.internal:host-gateway")
}
