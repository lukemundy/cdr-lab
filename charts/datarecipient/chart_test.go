package datarecipient_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/charts/internal/charttest"
)

const brandConfigMap = "brand.configMap=sorrel-brand"

// Verifies: DR-0616
func TestEachRequiredValueFailsTheRenderWithItsName(t *testing.T) {
	for _, value := range []string{
		"image.tag", "brand.id", "webApp.baseURI", "webApp.allowedHosts", "mail.smtpAddress", "mail.from",
		"database.host", "database.name", "database.ownerSecret", "database.serviceSecret", "pki.publicTLSSecret",
		"softwareProduct.id", "register.publicBaseURI", "register.secureBaseURI", "register.cacheInterval",
		"pki.clientTLSSecret", "pki.caBundleSecret", "contactEmail",
	} {
		_, err := charttest.Render(t, value+"=null")

		require.Error(t, err, value)
		assert.Contains(t, err.Error(), value)
	}
}

// Verifies: DR-0107, DR-0110
func TestTheValuesGiveExactlyOneBrand(t *testing.T) {
	for name, set := range map[string][]string{
		"no brand":   {"brand.preset=null"},
		"two brands": {brandConfigMap},
	} {
		_, err := charttest.Render(t, set...)

		require.Error(t, err, name)
		assert.Contains(t, err.Error(), "brand.preset", name)
		assert.Contains(t, err.Error(), "brand.configMap", name)
	}
}

// Verifies: DR-0111
func TestAPresetBrandNeedsNoFiles(t *testing.T) {
	objects := charttest.MustRender(t)
	main := charttest.Main(t, objects)

	assert.Equal(t, "sorrel", main.Vars()["DATA_RECIPIENT_BRAND"])
	assert.Equal(t, "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6", main.Vars()["DATA_RECIPIENT_BRAND_ID"])
	assert.NotContains(t, main.Vars(), "DATA_RECIPIENT_BRAND_DIR")

	for _, v := range charttest.Pod(t, objects).Volumes {
		assert.Empty(t, v.ConfigMap.Name, v.Name)
	}
}

// Verifies: DR-0112
func TestABrandConfigMapIsOneDirectoryOfTheMainContainer(t *testing.T) {
	objects := charttest.MustRender(t, "brand.preset=null", brandConfigMap)

	var volume string

	for _, v := range charttest.Pod(t, objects).Volumes {
		if v.ConfigMap.Name == "sorrel-brand" {
			volume = v.Name
		}
	}

	require.NotEmpty(t, volume)

	main := charttest.Main(t, objects)
	assert.Equal(t, "/brand", main.Vars()["DATA_RECIPIENT_BRAND_DIR"])
	assert.NotContains(t, main.Vars(), "DATA_RECIPIENT_BRAND")

	var mounted bool

	for _, m := range main.VolumeMounts {
		if m.Name == volume {
			mounted = true

			assert.Equal(t, "/brand", m.MountPath)
			assert.Empty(t, m.SubPath)
		}
	}

	assert.True(t, mounted)
}

// Verifies: DR-0010, DR-0604
func TestOnlyTheMigrationsGetTheOwnerCredentials(t *testing.T) {
	objects := charttest.MustRender(t)
	spec := charttest.Pod(t, objects)

	require.Len(t, spec.InitContainers, 1)
	migrate := spec.InitContainers[0]
	assert.Equal(t, []string{"migrate"}, migrate.Args)
	assert.Equal(t, "sorrel-owner:username", migrate.Vars()["PGUSER"])
	assert.Equal(t, "sorrel-owner:password", migrate.Vars()["PGPASSWORD"])
	assert.Empty(t, migrate.VolumeMounts, "the migrations need no files")
	assert.NotContains(t, migrate.Vars(), "DATA_RECIPIENT_BRAND", "the migrations need no brand")

	main := charttest.Main(t, objects)
	assert.Equal(t, []string{"serve"}, main.Args)
	assert.Equal(t, "sorrel-service:username", main.Vars()["PGUSER"])
	assert.Equal(t, "sorrel-service:password", main.Vars()["PGPASSWORD"])

	for name, value := range main.Vars() {
		assert.NotContains(t, value, "sorrel-owner", name)
	}
}

// Verifies: DR-0614
func TestOnePodRunsAtATime(t *testing.T) {
	deployment := charttest.Only(t, charttest.MustRender(t), "Deployment")

	require.NotNil(t, deployment.Spec.Replicas)
	assert.Equal(t, 1, *deployment.Spec.Replicas)
	assert.Equal(t, "Recreate", deployment.Spec.Strategy.Type)
}

// Verifies: DR-0612
func TestTheImageTagIsTheAppVersionWhenTheValuesGiveNoTag(t *testing.T) {
	const appVersion = "0123456789abcdef0123456789abcdef01234567"

	objects, err := charttest.RenderPackaged(t, appVersion, "image.tag=null")
	require.NoError(t, err)
	assert.Equal(t, "ghcr.io/lukemundy/cdr-lab/datarecipient:"+appVersion, charttest.Main(t, objects).Image)

	objects, err = charttest.RenderPackaged(t, appVersion, "image.tag=fedcba9")
	require.NoError(t, err)
	assert.Equal(t, "ghcr.io/lukemundy/cdr-lab/datarecipient:fedcba9", charttest.Main(t, objects).Image)
}

func TestTheImageIsTheTagAndTheOptionalDigest(t *testing.T) {
	digest := "sha256:" + string(bytes.Repeat([]byte("a"), 64))
	spec := charttest.Pod(t, charttest.MustRender(t, "image.digest="+digest))

	for _, c := range append(spec.InitContainers, spec.Containers...) {
		assert.Equal(t, "ghcr.io/lukemundy/cdr-lab/datarecipient:0123abc@"+digest, c.Image, c.Name)
	}
}

// Verifies: DR-0616
func TestTheDataRecipientGetsItsConfiguration(t *testing.T) {
	env := charttest.Main(t, charttest.MustRender(t)).Vars()

	for name, want := range map[string]string{
		"PGHOST":                      "postgres.test",
		"PGPORT":                      "5432",
		"PGDATABASE":                  "sorrel",
		"PGSSLMODE":                   "require",
		"WEB_APP_BASE_URI":            "https://sorrel.test:8585",
		"WEB_APP_ALLOWED_HOSTS":       "sorrel.test:8585",
		"WEB_APP_TLS_CERT_FILE":       "/tls/public/tls.crt",
		"WEB_APP_TLS_KEY_FILE":        "/tls/public/tls.key",
		"SMTP_ADDRESS":                "mail.test:25",
		"MAIL_FROM":                   "no-reply@sorrel.test",
		"CDR_CONTACT_EMAIL":           "cdr@sorrel.test",
		"OTEL_EXPORTER_OTLP_ENDPOINT": "http://otel.test:4318",
		"SOFTWARE_PRODUCT_ID":         "721450c3-5659-4316-aa02-934606b0f20c",
		"REGISTER_PUBLIC_BASE_URI":    "https://register.test:8081",
		"REGISTER_SECURE_BASE_URI":    "https://register.test:8083",
		"REGISTER_CACHE_INTERVAL":     "6h",
		"CLIENT_TLS_CERT_FILE":        "/tls/client/tls.crt",
		"CLIENT_TLS_KEY_FILE":         "/tls/client/tls.key",
		"CDR_CA_BUNDLE_FILE":          "/pki/ca-bundle/ca.crt",
		"PUBLIC_TLS_CERT_FILE":        "/tls/public/tls.crt",
		"PUBLIC_TLS_KEY_FILE":         "/tls/public/tls.key",
	} {
		assert.Equal(t, want, env[name], name)
	}
}

// Verifies: DR-0204, DR-0706, DR-0712
func TestEachSecretIsMountedReadOnlyAsADirectory(t *testing.T) {
	objects := charttest.MustRender(t, "pki.publicRootSecret=public-root")

	paths := map[string]string{}
	volumes := map[string]string{}

	for _, v := range charttest.Pod(t, objects).Volumes {
		volumes[v.Name] = v.Secret.SecretName
	}

	main := charttest.Main(t, objects)
	for _, m := range main.VolumeMounts {
		assert.True(t, m.ReadOnly, m.MountPath)
		assert.Empty(t, m.SubPath, m.MountPath)

		paths[volumes[m.Name]] = m.MountPath
	}

	assert.Equal(t, map[string]string{
		"sorrel-public-tls": "/tls/public",
		"sorrel-client-tls": "/tls/client",
		"cdr-ca-bundle":     "/pki/ca-bundle",
		"public-root":       "/pki/public-root",
	}, paths)
	assert.Equal(t, "/pki/public-root/ca.crt", main.Vars()["SSL_CERT_FILE"])
	assert.NotContains(t, charttest.Main(t, charttest.MustRender(t)).Vars(), "SSL_CERT_FILE")
}

// Verifies: DR-0014, DR-0203, DR-0637
func TestTheContainerAndTheServiceGiveTheInternalThePublicAndTheWebAppListeners(t *testing.T) {
	objects := charttest.MustRender(t)
	want := map[string]int{"internal": 8080, "public": 8081, "web-app": 8085}

	assert.Equal(t, want, charttest.ServicePorts(t, objects), "Service ports")

	got := map[string]int{}
	for _, p := range charttest.Main(t, objects).Ports {
		got[p.Name] = p.ContainerPort
	}

	assert.Equal(t, want, got, "container ports")
}

// Verifies: DR-0206
func TestTheWebAppGetsEachAllowedHost(t *testing.T) {
	main := charttest.Main(t, charttest.MustRender(t, "webApp.allowedHosts={sorrel.test:8585,localhost:8585}"))

	assert.Equal(t, "sorrel.test:8585,localhost:8585", main.Vars()["WEB_APP_ALLOWED_HOSTS"])
}

// Verifies: DR-0014
func TestTheProbesUseTheInternalListener(t *testing.T) {
	main := charttest.Main(t, charttest.MustRender(t))

	assert.Equal(t, "/livez", main.LivenessProbe.HTTPGet.Path)
	assert.Equal(t, 8080, main.LivenessProbe.HTTPGet.Port)
	assert.Equal(t, "/readyz", main.ReadinessProbe.HTTPGet.Path)
	assert.Equal(t, 8080, main.ReadinessProbe.HTTPGet.Port)
}

func TestAnotherServiceDoesNotRenameTheServiceOfTheChart(t *testing.T) {
	var names []string

	for _, o := range charttest.MustRender(t, "service.lb.controller=main", "service.lb.ports.web-app.port=8085") {
		if o.Kind == "Service" {
			names = append(names, o.Metadata.Name)
		}
	}

	assert.Contains(t, names, "test-datarecipient")
}

func TestThePodHasTheLeastPrivilege(t *testing.T) {
	spec := charttest.Pod(t, charttest.MustRender(t))

	require.NotNil(t, spec.AutomountServiceAccountToken)
	assert.False(t, *spec.AutomountServiceAccountToken)
	assert.True(t, spec.SecurityContext.RunAsNonRoot)
	assert.Equal(t, "RuntimeDefault", spec.SecurityContext.SeccompProfile.Type)

	for _, c := range append(spec.InitContainers, spec.Containers...) {
		require.NotNil(t, c.SecurityContext.AllowPrivilegeEscalation, c.Name)
		assert.False(t, *c.SecurityContext.AllowPrivilegeEscalation, c.Name)
		assert.True(t, c.SecurityContext.ReadOnlyRootFilesystem, c.Name)
		assert.Equal(t, []string{"ALL"}, c.SecurityContext.Capabilities.Drop, c.Name)
	}
}

func TestWithNoOTLPEndpointNoContainerGetsATelemetryVariable(t *testing.T) {
	spec := charttest.Pod(t, charttest.MustRender(t, "telemetry.otlpEndpoint=null"))

	for _, c := range append(spec.InitContainers, spec.Containers...) {
		for name := range c.Vars() {
			assert.NotContains(t, name, "OTEL_", c.Name)
		}
	}
}

// Verifies: DR-0625
func TestTheServiceReachesAPodThatIsNotReady(t *testing.T) {
	assert.True(t, charttest.Only(t, charttest.MustRender(t), "Service").Spec.PublishNotReadyAddresses)
}
