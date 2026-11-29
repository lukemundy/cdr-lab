package root

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/mail"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
	"github.com/lukemundy/cdr-lab/services/datarecipient/brands"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/branddir"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
)

type config struct {
	brand branddir.Brand
	// brandID is the dataRecipientBrandId of the brand on the Register. It names the session cookie.
	brandID string
	// webAppHosts are the Host header values of the web app, in lower case.
	webAppHosts []string
	webAppCert  certificatePaths
	// webAppBaseURI is the base URI of the links in the emails, with no trailing slash.
	webAppBaseURI string
	mail          email.Settings
	contactEmail  string
	participant   participantConfig
}

type participantConfig struct {
	softwareProductID string
	// The base URIs of the Register have no trailing slash.
	registerPublicBaseURI string
	registerSecureBaseURI string
	registerCacheInterval time.Duration
	clientCert            certificatePaths
	cdrCABundle           string
	publicCert            certificatePaths
}

// The listener, not the configuration, reads the files, because the reload lasts as long as the process.
type certificatePaths struct{ cert, key string }

func (f certificatePaths) watch(ctx context.Context, name string) (*cds.ServerCertificate, error) {
	return cds.WatchCertificateFiles(ctx, name, f.cert, f.key)
}

func loadConfig() (config, error) {
	var (
		cfg config
		err error
	)

	if cfg.brand, err = loadBrand(); err != nil {
		return config{}, err
	}

	if cfg.brandID = os.Getenv("DATA_RECIPIENT_BRAND_ID"); !websession.ValidName(cfg.brandID) {
		return config{}, errors.New(
			"set DATA_RECIPIENT_BRAND_ID to the dataRecipientBrandId of the brand on the Register, " +
				"which names the session cookie of the web app, with only the characters of a cookie name",
		)
	}

	if cfg.webAppHosts, err = webapp.Settings.LoadAllowedHosts(); err != nil {
		return config{}, err
	}

	cfg.webAppCert = certificatePaths{cert: os.Getenv("WEB_APP_TLS_CERT_FILE"), key: os.Getenv("WEB_APP_TLS_KEY_FILE")}
	if cfg.webAppCert.cert == "" || cfg.webAppCert.key == "" {
		return config{}, errors.New(
			"set WEB_APP_TLS_CERT_FILE and WEB_APP_TLS_KEY_FILE to the TLS certificate and key of the web app, " +
				"from the public CA of the deployment",
		)
	}

	if cfg.webAppBaseURI, err = loadBaseURI(os.Getenv("WEB_APP_BASE_URI")); err != nil {
		return config{}, errors.New("set WEB_APP_BASE_URI to the base URI that browsers use for the web app, " +
			"for example https://localhost:8585")
	}

	if cfg.mail, err = email.LoadSettings("members", "no-reply@sorrel.test"); err != nil {
		return config{}, err
	}

	cfg.contactEmail = os.Getenv("CDR_CONTACT_EMAIL")
	if contact, parseErr := mail.ParseAddress(cfg.contactEmail); parseErr != nil || contact.Name != "" ||
		contact.Address != cfg.contactEmail {
		return config{}, errors.New(
			"set CDR_CONTACT_EMAIL to the contact address of the brand, with no display name, " +
				"for example cdr@sorrel.test",
		)
	}

	if cfg.participant, err = loadParticipant(); err != nil {
		return config{}, err
	}

	return cfg, nil
}

var errNotABaseURI = errors.New("not an absolute URI with no path, no query and no fragment")

// loadBaseURI refuses a URI that is not an absolute HTTP or HTTPS URI with no path, no query and no fragment.
func loadBaseURI(value string) (string, error) {
	uri, err := url.Parse(value)
	if err != nil || (uri.Scheme != "https" && uri.Scheme != "http") || uri.Host == "" || uri.User != nil ||
		strings.Trim(uri.Path, "/") != "" || uri.RawQuery != "" || strings.Contains(value, "#") {
		return "", errNotABaseURI
	}

	return strings.TrimSuffix(value, "/"), nil
}

func loadParticipant() (participantConfig, error) {
	var (
		p    participantConfig
		errs []error
	)

	p.softwareProductID = os.Getenv("SOFTWARE_PRODUCT_ID")
	if uuid.Validate(p.softwareProductID) != nil {
		errs = append(
			errs,
			errors.New("set SOFTWARE_PRODUCT_ID to the software product ID of the instance on the Register"),
		)
	}

	for name, target := range map[string]*string{
		"REGISTER_PUBLIC_BASE_URI": &p.registerPublicBaseURI, "REGISTER_SECURE_BASE_URI": &p.registerSecureBaseURI,
	} {
		uri, err := loadBaseURI(os.Getenv(name))
		if err != nil || !strings.HasPrefix(uri, "https://") {
			errs = append(
				errs,
				fmt.Errorf("set %s to an https base URI of the Register, for example https://register:8081", name),
			)
		}

		*target = uri
	}

	interval, err := time.ParseDuration(os.Getenv("REGISTER_CACHE_INTERVAL"))
	if err != nil || interval <= 0 {
		errs = append(errs, errors.New("set REGISTER_CACHE_INTERVAL to the interval of the copy of the Register, "+
			"for example 6h"))
	}

	p.registerCacheInterval = interval

	p.clientCert = certificatePaths{cert: os.Getenv("CLIENT_TLS_CERT_FILE"), key: os.Getenv("CLIENT_TLS_KEY_FILE")}
	if p.clientCert.cert == "" || p.clientCert.key == "" {
		errs = append(errs, errors.New("set CLIENT_TLS_CERT_FILE and CLIENT_TLS_KEY_FILE to the client certificate "+
			"and key that the Register issued for the software product"))
	}

	if p.cdrCABundle = os.Getenv("CDR_CA_BUNDLE_FILE"); p.cdrCABundle == "" {
		errs = append(errs, errors.New("set CDR_CA_BUNDLE_FILE to the CA bundle of the CDR CA"))
	}

	p.publicCert = certificatePaths{cert: os.Getenv("PUBLIC_TLS_CERT_FILE"), key: os.Getenv("PUBLIC_TLS_KEY_FILE")}
	if p.publicCert.cert == "" || p.publicCert.key == "" {
		errs = append(errs, errors.New("set PUBLIC_TLS_CERT_FILE and PUBLIC_TLS_KEY_FILE to the TLS certificate and "+
			"key of the public listener, from the public CA of the deployment"))
	}

	return p, errors.Join(errs...)
}

// loadBrand reads the brand from a preset of the data recipient or from a brand directory, and validates it.
func loadBrand() (branddir.Brand, error) {
	preset, dir := os.Getenv("DATA_RECIPIENT_BRAND"), os.Getenv("DATA_RECIPIENT_BRAND_DIR")

	var (
		source  string
		brandFS fs.FS
	)

	switch {
	case preset != "" && dir != "":
		return branddir.Brand{}, errors.New("set only one of DATA_RECIPIENT_BRAND and DATA_RECIPIENT_BRAND_DIR")
	case preset != "":
		source = "DATA_RECIPIENT_BRAND " + preset

		var err error
		if brandFS, err = brands.Preset(preset); err != nil {
			return branddir.Brand{}, fmt.Errorf("DATA_RECIPIENT_BRAND: %w", err)
		}
	case dir != "":
		source = "DATA_RECIPIENT_BRAND_DIR " + dir

		// A root refuses a symbolic link out of the directory, and permits the relative links of a ConfigMap volume.
		root, err := os.OpenRoot(dir)
		if err != nil {
			return branddir.Brand{}, fmt.Errorf("%s: open the brand directory: %w", source, err)
		}
		defer func() { _ = root.Close() }()

		brandFS = root.FS()
	default:
		return branddir.Brand{}, fmt.Errorf(
			"set DATA_RECIPIENT_BRAND to the name of a preset brand (%s), "+
				"or DATA_RECIPIENT_BRAND_DIR to the path of a brand directory",
			strings.Join(brands.Names(), ", "),
		)
	}

	brand, err := branddir.Load(brandFS)
	if err != nil {
		return branddir.Brand{}, fmt.Errorf("%s: the brand is not valid:\n%w", source, err)
	}

	return brand, nil
}
