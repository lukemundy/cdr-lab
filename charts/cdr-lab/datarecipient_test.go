package cdrlab_test

import (
	"encoding/json"
	"net/url"
	"os"
	"slices"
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
	assert.Contains(t, err.Error(), "basalt, sorrel")
}

// Verifies: LAB-0139, DR-0615, DR-0616
func TestTheDataRecipientRunsItsPresetBrandWithItsDatabaseMailAndContactAddress(t *testing.T) {
	vars := recipientMain(t, render(t), "sorrel")

	assert.Equal(t, "sorrel", vars["DATA_RECIPIENT_BRAND"])
	assert.Equal(t, "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6", vars["DATA_RECIPIENT_BRAND_ID"])
	assert.Equal(t, "sorrel", vars["PGDATABASE"])
	assert.Equal(t, "sorrel-service:username", vars["PGUSER"])
	assert.Equal(t, "mail.test:25", vars["SMTP_ADDRESS"])
	assert.Equal(t, "no-reply@sorrel.test", vars["MAIL_FROM"])
	assert.Equal(t, "cdr@sorrel.test", vars["CDR_CONTACT_EMAIL"])
}

// Verifies: LAB-0030, LAB-0031, LAB-0032, LAB-0033, DR-0616
func TestTheWebAppBaseURIComesFromItsHostOrTheServiceName(t *testing.T) {
	assert.Equal(t, "https://sorrel:8085", recipientMain(t, render(t), "sorrel")["WEB_APP_BASE_URI"])
	assert.Equal(t, "https://sorrel.lab.test", recipientMain(t, renderLint(t), "sorrel")["WEB_APP_BASE_URI"])

	objects := renderLintNoRoutes(t, set("recipientBrands.sorrel.webApp.port=8585")...)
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

// seedRecipients gives the data recipient records of the Register seed of the release, by legal entity name.
func seedRecipients(t *testing.T, objects []object) map[string]map[string]any {
	t.Helper()

	var s struct {
		DataRecipients []map[string]any `json:"dataRecipients"`
	}
	require.NoError(t, json.Unmarshal([]byte(str(named(t, objects, "ConfigMap", "test-cdr-lab-seed"), "data",
		"participants.json")), &s))

	records := map[string]map[string]any{}
	for _, r := range s.DataRecipients {
		records[r["legalEntityName"].(string)] = r
	}

	return records
}

func productOf(record map[string]any) (brand, product map[string]any) {
	brand = record["dataRecipientBrands"].([]any)[0].(map[string]any)

	return brand, brand["softwareProducts"].([]any)[0].(map[string]any)
}

const (
	sorrelBrandID = "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6"
	basaltBrandID = "70b54021-6e76-494a-aee7-cb50afc5ab3c"
)

// Verifies: LAB-0136, DR-0630, DR-0632
func TestTheSeedHasTheRecordOfEachPresetBrandWithTheURIsOfItsListeners(t *testing.T) {
	for _, c := range []struct {
		name, legalEntity, brandID string
		objects                    []object
		webApp, public             string
	}{
		{
			name: "sorrel, service names", legalEntity: "Sorrel Pty Ltd", brandID: sorrelBrandID,
			objects: render(t), webApp: "https://sorrel:8085", public: "https://sorrel:8081",
		},
		{
			name: "sorrel, external hosts", legalEntity: "Sorrel Pty Ltd", brandID: sorrelBrandID,
			objects: renderLint(t), webApp: "https://sorrel.lab.test", public: "https://cdr.sorrel.lab.test",
		},
		{
			name: "basalt, external hosts", legalEntity: "Basalt Pty Ltd", brandID: basaltBrandID,
			objects: renderLint(t), webApp: "https://basalt.lab.test", public: "https://cdr.basalt.lab.test",
		},
	} {
		record, ok := seedRecipients(t, c.objects)[c.legalEntity]
		require.True(t, ok, c.name)

		brand, product := productOf(record)

		assert.Equal(t, "ACTIVE", record["status"], c.name)
		assert.Equal(t, c.brandID, brand["dataRecipientBrandId"], c.name)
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

// A data holder gives a different pairwise sub for each host of a sector identifier URI (DH-0509, DH-0510).
//
// Verifies: DR-0730
func TestThePresetBrandsOfAReleaseHaveSectorIdentifierURIsOnDifferentHosts(t *testing.T) {
	for name, objects := range map[string][]object{
		"service names": render(t, set(
			"recipientBrands.basalt.database.name=basalt",
			"recipientBrands.basalt.database.ownerSecret=basalt-owner",
			"recipientBrands.basalt.database.serviceSecret=basalt-service",
			"recipientBrands.basalt.mail.smtpAddress=mail.test:25",
			"recipientBrands.basalt.mail.from=no-reply@basalt.test",
			"recipientBrands.basalt.contactEmail=cdr@basalt.test",
		)...),
		"external hosts": renderLint(t),
	} {
		hosts := map[string]bool{}

		for _, legalEntity := range []string{"Sorrel Pty Ltd", "Basalt Pty Ltd"} {
			record, ok := seedRecipients(t, objects)[legalEntity]
			require.True(t, ok, "%s: %s", name, legalEntity)

			_, product := productOf(record)
			uri, err := url.Parse(product["sectorIdentifierUri"].(string))
			require.NoError(t, err)

			hosts[uri.Hostname()] = true
		}

		assert.Len(t, hosts, 2, name)
	}
}

// Verifies: LAB-0136
func TestThePresetRecordsOfTheChartAreTheirRecordsInTheLabSeed(t *testing.T) {
	var chart, lab struct {
		DataRecipients []map[string]any `json:"dataRecipients"`
	}

	data, err := os.ReadFile("files/preset-recipients.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &chart))

	data, err = os.ReadFile("../../services/register/seed/example.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &lab))

	var names []string

	for _, preset := range chart.DataRecipients {
		names = append(names, preset["legalEntityName"].(string))
		i := slices.IndexFunc(lab.DataRecipients, func(r map[string]any) bool {
			return r["legalEntityId"] == preset["legalEntityId"]
		})
		require.NotEqual(t, -1, i, "the lab seed has no record of %s", preset["legalEntityName"])
		assert.Equal(t, lab.DataRecipients[i], preset)
	}

	assert.ElementsMatch(t, []string{"Sorrel Pty Ltd", "Basalt Pty Ltd"}, names)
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
