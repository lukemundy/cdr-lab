package cdrlab_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func recipientMain(t *testing.T, objects []object, brand string) map[string]string {
	t.Helper()

	return env(container(t, named(t, objects, "Deployment", "test-cdr-lab-"+brand), "main"))
}

// Verifies: LAB-0139, LAB-0140
func TestADataRecipientKeyMustBeAPresetName(t *testing.T) {
	err := renderErr(t, set("recipientBrands.fernleaf.database.name=x")...)

	assert.Contains(t, err.Error(), "recipientBrands.fernleaf")
	assert.Contains(t, err.Error(), "sorrel")
}

// Verifies: LAB-0139, DR-0615
func TestTheDataRecipientRunsItsPresetBrandWithItsDatabaseAndMail(t *testing.T) {
	vars := recipientMain(t, render(t), "sorrel")

	assert.Equal(t, "sorrel", vars["DATA_RECIPIENT_BRAND"])
	assert.Equal(t, "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6", vars["DATA_RECIPIENT_BRAND_ID"])
	assert.Equal(t, "sorrel", vars["PGDATABASE"])
	assert.Equal(t, "sorrel-service:username", vars["PGUSER"])
	assert.Equal(t, "mail.test:25", vars["SMTP_ADDRESS"])
	assert.Equal(t, "no-reply@sorrel.test", vars["MAIL_FROM"])
}

// Verifies: LAB-0030, LAB-0031, LAB-0032, LAB-0033, DR-0616
func TestTheWebAppBaseURIComesFromItsHostOrTheServiceName(t *testing.T) {
	assert.Equal(t, "https://sorrel:8085", recipientMain(t, render(t), "sorrel")["WEB_APP_BASE_URI"])
	assert.Equal(t, "https://sorrel.lab.test", recipientMain(t, renderLint(t), "sorrel")["WEB_APP_BASE_URI"])

	objects := renderLint(t, set("recipientBrands.sorrel.webApp.port=8585")...)
	assert.Equal(t, "https://sorrel.lab.test:8585", recipientMain(t, objects, "sorrel")["WEB_APP_BASE_URI"])
}

// Verifies: DR-0206
func TestTheWebAppAllowsItsHostAndTheServiceName(t *testing.T) {
	assert.Equal(t, "sorrel:8085", recipientMain(t, render(t), "sorrel")["WEB_APP_ALLOWED_HOSTS"])
	assert.Equal(t, "sorrel.lab.test,sorrel:8085", recipientMain(t, renderLint(t), "sorrel")["WEB_APP_ALLOWED_HOSTS"])
}

// Verifies: DR-0204, DR-0706, DR-0712, LAB-0042
func TestTheDataRecipientMountsItsPublicCertificateItsClientCertificateAndTheCABundle(t *testing.T) {
	for _, objects := range [][]object{render(t), renderLint(t)} {
		d := named(t, objects, "Deployment", "test-cdr-lab-sorrel")
		vars := env(container(t, d, "main"))

		assert.Subset(t, mountedSecrets(d), []string{"sorrel-public-tls", "sorrel-client-tls", "cdr-ca-bundle"})
		assert.NotContains(t, mountedSecrets(d), "cdr-ca-intermediate")
		assert.Equal(t, "/tls/public/tls.crt", vars["WEB_APP_TLS_CERT_FILE"])
		assert.Equal(t, "/tls/public/tls.crt", vars["PUBLIC_TLS_CERT_FILE"])
		assert.Equal(t, "/tls/client/tls.crt", vars["CLIENT_TLS_CERT_FILE"])
		assert.Equal(t, "/pki/ca-bundle/ca.crt", vars["CDR_CA_BUNDLE_FILE"])
	}
}

// Verifies: DR-0616, DR-0636
func TestTheDataRecipientCallsTheRegisterAtItsServiceName(t *testing.T) {
	vars := recipientMain(t, render(t), "sorrel")

	assert.Equal(t, "721450c3-5659-4316-aa02-934606b0f20c", vars["SOFTWARE_PRODUCT_ID"])
	assert.Equal(t, "https://register:8081", vars["REGISTER_PUBLIC_BASE_URI"])
	assert.Equal(t, "https://register:8083", vars["REGISTER_SECURE_BASE_URI"])
	assert.Equal(t, "1m", vars["REGISTER_CACHE_INTERVAL"])

	err := renderErr(t, set("dataRecipients.registerCacheInterval=")...)
	assert.Contains(t, err.Error(), "dataRecipients.registerCacheInterval")
}

// Verifies: LAB-0136, DR-0630, DR-0632
func TestTheSeedHasTheRecordOfSorrelWithTheURIsOfItsListeners(t *testing.T) {
	for _, c := range []struct {
		name           string
		objects        []object
		webApp, public string
	}{
		{name: "service names", objects: render(t), webApp: "https://sorrel:8085", public: "https://sorrel:8081"},
		{
			name: "external hosts", objects: renderLint(t),
			webApp: "https://sorrel.lab.test", public: "https://cdr.sorrel.lab.test",
		},
	} {
		var s struct {
			DataRecipients []map[string]any `json:"dataRecipients"`
		}
		require.NoError(t, json.Unmarshal([]byte(str(named(t, c.objects, "ConfigMap", "test-cdr-lab-seed"), "data",
			"participants.json")), &s))

		record := s.DataRecipients[0]
		brand := record["dataRecipientBrands"].([]any)[0].(map[string]any)
		product := brand["softwareProducts"].([]any)[0].(map[string]any)

		assert.Equal(t, "Sorrel Pty Ltd", record["legalEntityName"], c.name)
		assert.Equal(t, "ACTIVE", record["status"], c.name)
		assert.Equal(t, "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6", brand["dataRecipientBrandId"], c.name)
		assert.Equal(t, "ACTIVE", brand["status"], c.name)
		assert.Equal(t, "ACTIVE", product["status"], c.name)

		for field, want := range map[string]any{
			"clientUri":           c.webApp,
			"redirectUris":        []any{c.webApp + "/connect/callback"},
			"policyUri":           c.webApp + "/cdr-policy",
			"tosUri":              c.webApp + "/cdr-policy",
			"logoUri":             c.webApp + "/brand/logo.svg",
			"jwksUri":             c.public + "/jwks",
			"sectorIdentifierUri": c.public + "/sector-identifier.json",
			"revocationUri":       c.public + "/arrangements/revoke",
			"recipientBaseUri":    c.public,
		} {
			assert.Equal(t, want, product[field], "%s: %s", c.name, field)
		}

		assert.Equal(t, c.webApp+"/brand/logo.svg", record["logoUri"], c.name)
		assert.Equal(t, c.webApp+"/brand/logo.svg", brand["logoUri"], c.name)
	}
}

// Verifies: LAB-0136
func TestThePresetRecordOfSorrelIsItsRecordInTheLabSeed(t *testing.T) {
	var chart, lab struct {
		DataRecipients []map[string]any `json:"dataRecipients"`
	}

	data, err := os.ReadFile("files/preset-recipients.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &chart))

	data, err = os.ReadFile("../../services/register/seed/example.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &lab))

	require.Len(t, chart.DataRecipients, 1)

	for _, r := range lab.DataRecipients {
		if r["legalEntityId"] == chart.DataRecipients[0]["legalEntityId"] {
			assert.Equal(t, r, chart.DataRecipients[0])
			return
		}
	}

	t.Fatal("the lab seed has no record of sorrel")
}

// Verifies: LAB-0138, DR-0634
func TestAJobAndADailyCronJobGetTheClientCertificateOfSorrel(t *testing.T) {
	objects := render(t)
	want := []string{
		"cert", "issue", "-register-url", "http://register:8080", "-kind", "client",
		"-legal-entity-id", "2f99074e-10b2-4f8c-9a7b-e813478d225c",
		"-software-product-id", "721450c3-5659-4316-aa02-934606b0f20c",
		"-cn", "Sorrel Web", "-o", "Sorrel", "-secret", "sorrel-client-tls",
	}

	assert.Equal(t, want, strs(container(t, named(t, objects, "Job", "test-cdr-lab-sorrel-cert-r1"), "main"), "args"))
	assert.Equal(t, want, strs(container(t, named(t, objects, "CronJob", "test-cdr-lab-sorrel-renew"), "main"), "args"))
}

// Verifies: DR-0614
func TestOneDataRecipientPodRunsAtATime(t *testing.T) {
	d := named(t, render(t), "Deployment", "test-cdr-lab-sorrel")

	assert.Equal(t, "1", str(d, "spec", "replicas"))
	assert.Equal(t, "Recreate", str(d, "spec", "strategy", "type"))
}

func TestAReleaseCanHaveNoDataRecipient(t *testing.T) {
	objects := render(t, set("recipientBrands=null")...)

	for _, d := range ofKind(objects, "Deployment") {
		assert.NotEqual(t, "test-cdr-lab-sorrel", str(d, "metadata", "name"))
	}
}

// Verifies: DR-0625
func TestTheServiceOfSorrelReachesAPodThatIsNotReady(t *testing.T) {
	assert.Equal(t, "true", str(named(t, render(t), "Service", "sorrel"), "spec", "publishNotReadyAddresses"))
	assert.Empty(t, str(named(t, render(t), "Service", "wattle-bank"), "spec", "publishNotReadyAddresses"))
}
