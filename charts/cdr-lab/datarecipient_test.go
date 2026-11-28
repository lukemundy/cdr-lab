package cdrlab_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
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

// Verifies: DR-0204, LAB-0042
func TestTheDataRecipientMountsOnlyItsWebAppCertificate(t *testing.T) {
	for _, objects := range [][]object{render(t), renderLint(t)} {
		d := named(t, objects, "Deployment", "test-cdr-lab-sorrel")

		assert.Equal(t, []string{"sorrel-public-tls"}, mountedSecrets(d))
		assert.Equal(t, "/tls/public/tls.crt", env(container(t, d, "main"))["WEB_APP_TLS_CERT_FILE"])
	}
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
