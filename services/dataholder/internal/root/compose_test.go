package root

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

// Verifies: DH-1310, DH-1311
func TestEachBankInstanceOfTheLabPublishesItsListenersInItsPortBlock(t *testing.T) {
	data, err := os.ReadFile("../../../../compose.yaml")
	require.NoError(t, err)

	var compose struct {
		Services map[string]struct {
			Ports []string `yaml:"ports"`
		} `yaml:"services"`
	}
	require.NoError(t, yaml.Unmarshal(data, &compose))

	blocks := map[string]int{"wattle-bank": 8180, "redgum-bank": 8280, "harbour-bank": 8380, "kestrel-bank": 8480}
	listeners := []int{internalPort, apiPort, securePort, bankSitePort}

	for name, block := range blocks {
		t.Run(name, func(t *testing.T) {
			service, ok := compose.Services[name]
			require.True(t, ok, "compose.yaml has no service %s", name)

			var want []string
			for _, port := range listeners {
				want = append(want, fmt.Sprintf("127.0.0.1:%d:%d", block+port%10, port))
			}

			assert.ElementsMatch(t, want, service.Ports)
		})
	}
}

// Verifies: DH-2674, DH-2677
func TestEachBankInstanceOfTheLabHasABrowserBaseURIOnTheHostAndResolvesTheHost(t *testing.T) {
	data, err := os.ReadFile("../../../../compose.yaml")
	require.NoError(t, err)

	var compose struct {
		Services map[string]struct {
			Environment map[string]string `yaml:"environment"`
			ExtraHosts  []string          `yaml:"extra_hosts"`
		} `yaml:"services"`
	}
	require.NoError(t, yaml.Unmarshal(data, &compose))

	browserBaseURLs := map[string]string{
		// The openid-conformance task changes the browser base URI of the default preset brand.
		"wattle-bank":  "${WATTLE_BANK_BROWSER_BASE_URL:-https://localhost:8181}",
		"redgum-bank":  "https://localhost:8281",
		"harbour-bank": "https://localhost:8381",
		"kestrel-bank": "https://localhost:8481",
	}

	for name, want := range browserBaseURLs {
		t.Run(name, func(t *testing.T) {
			service, ok := compose.Services[name]
			require.True(t, ok, "compose.yaml has no service %s", name)

			assert.Equal(t, want, service.Environment["BROWSER_BASE_URL"])
			assert.Contains(t, service.ExtraHosts, "host.docker.internal:host-gateway")
		})
	}
}
