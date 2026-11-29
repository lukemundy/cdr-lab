package root

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

type composeService struct {
	Profiles    []string          `yaml:"profiles"`
	Ports       []string          `yaml:"ports"`
	Environment map[string]string `yaml:"environment"`
}

var presets = []struct {
	name, legalEntityName, brandID, softwareProductID string
	profiles                                          []string
	portBlock                                         int
}{
	{
		name: "sorrel", legalEntityName: "Sorrel Pty Ltd", brandID: testBrandID,
		softwareProductID: testSoftwareProductID, portBlock: 8580,
	},
	{
		name: "basalt", legalEntityName: "Basalt Pty Ltd", brandID: "70b54021-6e76-494a-aee7-cb50afc5ab3c",
		softwareProductID: "0102a42c-3dca-4db4-af30-3c4b3fe87413", profiles: []string{"all-recipients"},
		portBlock: 8680,
	},
}

func composeServices(t *testing.T) map[string]composeService {
	t.Helper()

	data, err := os.ReadFile("../../../../compose.yaml")
	require.NoError(t, err)

	var compose struct {
		Services map[string]composeService `yaml:"services"`
	}
	require.NoError(t, yaml.Unmarshal(data, &compose))

	return compose.Services
}

func presetService(t *testing.T, name string) composeService {
	t.Helper()

	service, ok := composeServices(t)[name]
	require.True(t, ok, "compose.yaml has no service %s", name)

	return service
}

// Verifies: DR-0600, DR-0601, DR-0609
func TestTheLabRunsSorrelWithNoProfileAndBasaltWithTheProfileAllRecipients(t *testing.T) {
	services := composeServices(t)

	for _, p := range presets {
		for _, name := range []string{p.name, p.name + "-migrate"} {
			service, ok := services[name]
			require.True(t, ok, "compose.yaml has no service %s", name)
			assert.Equal(t, p.profiles, service.Profiles, name)
		}

		env := services[p.name].Environment
		assert.Equal(t, p.name, env["DATA_RECIPIENT_BRAND"])
		assert.Equal(t, p.brandID, env["DATA_RECIPIENT_BRAND_ID"])
		assert.Equal(t, p.name, env["PGDATABASE"])
		assert.Equal(t, p.name, env["PGUSER"])
		assert.Equal(t, p.name, services[p.name+"-migrate"].Environment["PGDATABASE"])
	}
}

// Verifies: DR-0602, DR-0603, DR-0637
func TestTheLabPublishesTheListenersOfEachPresetBrandInItsPortBlockOnTheLoopbackOnly(t *testing.T) {
	for _, p := range presets {
		var want []string
		for _, port := range []int{internalPort, publicPort, webAppPort} {
			want = append(want, fmt.Sprintf("127.0.0.1:%d:%d", p.portBlock+port%10, port))
		}

		assert.ElementsMatch(t, want, presetService(t, p.name).Ports, p.name)
	}
}

// Verifies: DR-0606, DR-0607, DR-1209
func TestTheLabGivesEachPresetBrandTheMailSinkAndTheBaseURIOfTheHost(t *testing.T) {
	for _, p := range presets {
		env := presetService(t, p.name).Environment
		webApp := fmt.Sprintf("localhost:%d", p.portBlock+5)

		assert.Equal(t, "mail:1025", env["SMTP_ADDRESS"], p.name)
		assert.Equal(t, "no-reply@"+p.name+".test", env["MAIL_FROM"])
		assert.Equal(t, "cdr@"+p.name+".test", env["CDR_CONTACT_EMAIL"])
		assert.Equal(t, "https://"+webApp, env["WEB_APP_BASE_URI"])
		assert.Equal(t, fmt.Sprintf("%s,127.0.0.1:%d", webApp, p.portBlock+5), env["WEB_APP_ALLOWED_HOSTS"])
	}
}

// Verifies: DR-0635, DR-0636
func TestTheLabGivesEachPresetBrandItsSoftwareProductAndTheRegisterOnTheLabNetwork(t *testing.T) {
	for _, p := range presets {
		env := presetService(t, p.name).Environment

		assert.Equal(t, p.softwareProductID, env["SOFTWARE_PRODUCT_ID"], p.name)
		assert.Equal(t, "https://register:8081", env["REGISTER_PUBLIC_BASE_URI"], p.name)
		assert.Equal(t, "https://register:8083", env["REGISTER_SECURE_BASE_URI"], p.name)
		assert.Equal(t, "1m", env["REGISTER_CACHE_INTERVAL"], p.name)
	}
}

type seedRecipient struct {
	LegalEntityName     string `json:"legalEntityName"`
	AccreditationNumber string `json:"accreditationNumber"`
	Status              string `json:"status"`
	DataRecipientBrands []struct {
		DataRecipientBrandID string `json:"dataRecipientBrandId"`
		Status               string `json:"status"`
		SoftwareProducts     []struct {
			SoftwareProductID   string   `json:"softwareProductId"`
			Status              string   `json:"status"`
			RedirectURIs        []string `json:"redirectUris"`
			JWKSURI             string   `json:"jwksUri"`
			SectorIdentifierURI string   `json:"sectorIdentifierUri"`
			RecipientBaseURI    string   `json:"recipientBaseUri"`
			RevocationURI       string   `json:"revocationUri"`
			ClientURI           string   `json:"clientUri"`
			Scopes              []string `json:"scopes"`
		} `json:"softwareProducts"`
	} `json:"dataRecipientBrands"`
}

// Verifies: DR-0630, DR-0631, DR-0632, DR-0633, DR-0730
func TestTheRegisterSeedHasARecordOfEachPresetBrandWithItsOwnLegalEntity(t *testing.T) {
	data, err := os.ReadFile("../../../../services/register/seed/example.json")
	require.NoError(t, err)

	var seed struct {
		DataRecipients []seedRecipient `json:"dataRecipients"`
	}
	require.NoError(t, json.Unmarshal(data, &seed))

	records := map[string]seedRecipient{}
	for _, r := range seed.DataRecipients {
		records[r.LegalEntityName] = r
	}

	accreditations := map[string]bool{}

	for _, p := range presets {
		r, ok := records[p.legalEntityName]
		require.True(t, ok, "the seed has no legal entity %s", p.legalEntityName)
		require.Len(t, r.DataRecipientBrands, 1)
		brand := r.DataRecipientBrands[0]
		require.Len(t, brand.SoftwareProducts, 1)
		product := brand.SoftwareProducts[0]

		assert.False(t, accreditations[r.AccreditationNumber], "two preset brands have one accreditation number")
		accreditations[r.AccreditationNumber] = true

		assert.Equal(t, []string{"ACTIVE", "ACTIVE", "ACTIVE"}, []string{r.Status, brand.Status, product.Status})
		assert.Equal(t, p.brandID, brand.DataRecipientBrandID)
		assert.Equal(t, p.softwareProductID, product.SoftwareProductID)

		webApp := fmt.Sprintf("https://localhost:%d", p.portBlock+5)
		public := "https://" + p.name + ":8081"

		assert.Equal(t, []string{webApp + "/connect/callback"}, product.RedirectURIs)
		assert.Equal(t, webApp, product.ClientURI)
		assert.Equal(t, public+"/jwks", product.JWKSURI)
		assert.Equal(t, public+"/sector-identifier.json", product.SectorIdentifierURI)
		assert.Equal(t, public, product.RecipientBaseURI)
		assert.Equal(t, public+"/arrangements/revoke", product.RevocationURI)
		assert.Equal(t,
			[]string{"openid", "profile", "bank:accounts.basic:read", "bank:transactions:read", "cdr:registration"},
			product.Scopes)
	}
}
