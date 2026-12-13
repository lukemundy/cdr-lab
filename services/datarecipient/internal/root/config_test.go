package root

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testBrandDir is a valid brand directory with the brand name "Fernleaf".
const testBrandDir = "../adapter/branddir/testdata/valid"

const (
	webAppHost  = "localhost:8585"
	testBrandID = "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6"
	// The software product ID of sorrel in the lab seed.
	testSoftwareProductID = "721450c3-5659-4316-aa02-934606b0f20c"
)

// certificateFiles writes one self-signed certificate and its key.
func certificateFiles(t *testing.T) (certFile, keyFile string) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "sorrel.example"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)

	dir := t.TempDir()
	certFile, keyFile = filepath.Join(dir, "tls.crt"), filepath.Join(dir, "tls.key")
	require.NoError(t, os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600))
	require.NoError(t, os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600))

	return certFile, keyFile
}

func serveSettings(t *testing.T) map[string]string {
	t.Helper()

	certFile, keyFile := certificateFiles(t)

	return map[string]string{
		"DATA_RECIPIENT_BRAND_DIR": testBrandDir,
		"DATA_RECIPIENT_BRAND_ID":  testBrandID,
		"WEB_APP_ALLOWED_HOSTS":    webAppHost,
		"WEB_APP_TLS_CERT_FILE":    certFile,
		"WEB_APP_TLS_KEY_FILE":     keyFile,
		"WEB_APP_BASE_URI":         "https://" + webAppHost,
		"SMTP_ADDRESS":             "mail.example:25",
		"MAIL_FROM":                "no-reply@fernleaf.test",
		"CDR_CONTACT_EMAIL":        "cdr@fernleaf.test",
		"SOFTWARE_PRODUCT_ID":      testSoftwareProductID,
		"REGISTER_PUBLIC_BASE_URI": "https://register.example:8081",
		"REGISTER_SECURE_BASE_URI": "https://register.example:8083/",
		"REGISTER_CACHE_INTERVAL":  "1m",
		"CLIENT_TLS_CERT_FILE":     certFile,
		"CLIENT_TLS_KEY_FILE":      keyFile,
		"CDR_CA_BUNDLE_FILE":       certFile,
		"PUBLIC_TLS_CERT_FILE":     certFile,
		"PUBLIC_TLS_KEY_FILE":      keyFile,
	}
}

// setServe sets every serve setting, and clears the other brand setting.
func setServe(t *testing.T) {
	t.Helper()

	t.Setenv("DATA_RECIPIENT_BRAND", "")

	for name, value := range serveSettings(t) {
		t.Setenv(name, value)
	}
}

func TestTheConfigurationLoadsWhenEachSettingIsPresent(t *testing.T) {
	setServe(t)

	cfg, err := loadConfig()

	require.NoError(t, err)
	assert.Equal(t, "Fernleaf", cfg.brand.Name)
	assert.Equal(t, testBrandID, cfg.brandID)
	assert.Equal(t, []string{webAppHost}, cfg.webAppHosts)
	assert.NotEmpty(t, cfg.webAppCert.cert)
	assert.NotEmpty(t, cfg.webAppCert.key)
	assert.Equal(t, "https://localhost:8585", cfg.webAppBaseURI)
	assert.Equal(t, "mail.example:25", cfg.mail.SMTPAddress)
	assert.Equal(t, "no-reply@fernleaf.test", cfg.mail.From)
	assert.Equal(t, "cdr@fernleaf.test", cfg.contactEmail)
	assert.Equal(t, testSoftwareProductID, cfg.participant.softwareProductID)
	assert.Equal(t, "https://register.example:8081", cfg.participant.registerPublicBaseURI)
	assert.Equal(t, "https://register.example:8083", cfg.participant.registerSecureBaseURI)
	assert.Equal(t, time.Minute, cfg.participant.registerCacheInterval)
	assert.NotEmpty(t, cfg.participant.clientCert.key)
	assert.NotEmpty(t, cfg.participant.cdrCABundle)
	assert.NotEmpty(t, cfg.participant.publicCert.key)
}

// Verifies: DR-0011, DR-0102, DR-0206, DR-0207, DR-0500, DR-0700, DR-0701, DR-0712, DR-0716, DR-1206
func TestServeDoesNotStartWithoutASettingAndTheErrorNamesIt(t *testing.T) {
	// The error for a missing brand names the two brand settings.
	tests := map[string]string{
		"DATA_RECIPIENT_BRAND_DIR": "DATA_RECIPIENT_BRAND",
		"DATA_RECIPIENT_BRAND_ID":  "DATA_RECIPIENT_BRAND_ID",
		"WEB_APP_ALLOWED_HOSTS":    "WEB_APP_ALLOWED_HOSTS",
		"WEB_APP_TLS_CERT_FILE":    "WEB_APP_TLS_CERT_FILE",
		"WEB_APP_TLS_KEY_FILE":     "WEB_APP_TLS_KEY_FILE",
		"WEB_APP_BASE_URI":         "WEB_APP_BASE_URI",
		"SMTP_ADDRESS":             "SMTP_ADDRESS",
		"MAIL_FROM":                "MAIL_FROM",
		"CDR_CONTACT_EMAIL":        "CDR_CONTACT_EMAIL",
		"SOFTWARE_PRODUCT_ID":      "SOFTWARE_PRODUCT_ID",
		"REGISTER_PUBLIC_BASE_URI": "REGISTER_PUBLIC_BASE_URI",
		"REGISTER_SECURE_BASE_URI": "REGISTER_SECURE_BASE_URI",
		"REGISTER_CACHE_INTERVAL":  "REGISTER_CACHE_INTERVAL",
		"CLIENT_TLS_CERT_FILE":     "CLIENT_TLS_CERT_FILE",
		"CLIENT_TLS_KEY_FILE":      "CLIENT_TLS_KEY_FILE",
		"CDR_CA_BUNDLE_FILE":       "CDR_CA_BUNDLE_FILE",
		"PUBLIC_TLS_CERT_FILE":     "PUBLIC_TLS_CERT_FILE",
		"PUBLIC_TLS_KEY_FILE":      "PUBLIC_TLS_KEY_FILE",
	}
	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			setServe(t)
			t.Setenv(name, "")

			_, err := loadConfig()

			assert.ErrorContains(t, err, want)
		})
	}
}

// Verifies: DR-0103
func TestServeDoesNotStartWithABrandIDThatACookieNameCannotContain(t *testing.T) {
	for _, value := range []string{"a b", "brand;id", "brand=id"} {
		t.Run(value, func(t *testing.T) {
			setServe(t)
			t.Setenv("DATA_RECIPIENT_BRAND_ID", value)

			_, err := loadConfig()

			assert.ErrorContains(t, err, "DATA_RECIPIENT_BRAND_ID")
		})
	}
}

// Verifies: DR-0107, DR-0110
func TestServeNeedsExactlyOneBrandSetting(t *testing.T) {
	setServe(t)
	t.Setenv("DATA_RECIPIENT_BRAND", "sorrel")

	_, err := loadConfig()

	assert.ErrorContains(t, err, "set only one of DATA_RECIPIENT_BRAND and DATA_RECIPIENT_BRAND_DIR")
}

// Verifies: DR-0111, DR-0121
func TestThePresetBrandSorrelLoadsWithNoFileOutsideTheDataRecipient(t *testing.T) {
	setServe(t)
	t.Setenv("DATA_RECIPIENT_BRAND_DIR", "")
	t.Setenv("DATA_RECIPIENT_BRAND", "sorrel")

	cfg, err := loadConfig()

	require.NoError(t, err)
	assert.Equal(t, "Sorrel", cfg.brand.Name)
}

func TestAnUnknownPresetBrandGivesTheNamesOfThePresets(t *testing.T) {
	setServe(t)
	t.Setenv("DATA_RECIPIENT_BRAND_DIR", "")
	t.Setenv("DATA_RECIPIENT_BRAND", "fernleaf")

	_, err := loadConfig()

	assert.ErrorContains(t, err, "sorrel")
}

// Verifies: DR-0120
func TestABrandDirectoryThatIsNotValidStopsTheStartAndTheErrorNamesTheFile(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS(testBrandDir)))
	require.NoError(t, os.Remove(filepath.Join(dir, "mark.svg")))

	setServe(t)
	t.Setenv("DATA_RECIPIENT_BRAND_DIR", dir)

	_, err := loadConfig()

	require.ErrorContains(t, err, "DATA_RECIPIENT_BRAND_DIR")
	assert.ErrorContains(t, err, "mark.svg")
}

// Verifies: DR-0207
func TestTheBaseURIOfTheWebAppIsAnAbsoluteURIWithNoPath(t *testing.T) {
	for value, want := range map[string]string{
		"https://localhost:8585":   "https://localhost:8585",
		"https://localhost:8585/":  "https://localhost:8585",
		"https://sorrel.lab.test":  "https://sorrel.lab.test",
		"http://sorrel.cluster:80": "http://sorrel.cluster:80",
	} {
		t.Run(value, func(t *testing.T) {
			setServe(t)
			t.Setenv("WEB_APP_BASE_URI", value)

			cfg, err := loadConfig()

			require.NoError(t, err)
			assert.Equal(t, want, cfg.webAppBaseURI)
		})
	}

	for _, value := range []string{
		"localhost:8585", "ftp://localhost", "https://", "https://localhost/app", "https://localhost?a=1",
		"https://localhost#x", "https://user@localhost",
	} {
		t.Run(value, func(t *testing.T) {
			setServe(t)
			t.Setenv("WEB_APP_BASE_URI", value)

			_, err := loadConfig()

			require.ErrorContains(t, err, "WEB_APP_BASE_URI")
		})
	}
}

// Verifies: MAIL-0003
func TestTheSenderAddressOfTheDataRecipientIsAnAddressOnly(t *testing.T) {
	setServe(t)
	t.Setenv("MAIL_FROM", "Sorrel <no-reply@sorrel.test>")

	_, err := loadConfig()

	require.ErrorContains(t, err, "MAIL_FROM: must be only the sender address, with no display name")
}

// Verifies: DR-1206
func TestTheContactAddressOfTheBrandIsAnAddressOnly(t *testing.T) {
	for _, value := range []string{"Sorrel <cdr@sorrel.test>", "cdr", "cdr@sorrel.test, other@sorrel.test"} {
		t.Run(value, func(t *testing.T) {
			setServe(t)
			t.Setenv("CDR_CONTACT_EMAIL", value)

			_, err := loadConfig()

			require.ErrorContains(t, err, "CDR_CONTACT_EMAIL")
		})
	}
}
