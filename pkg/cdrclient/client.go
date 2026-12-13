// Package cdrclient provides a software product's calls to the CDR Register and to the data holders.
package cdrclient

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cds"
)

const (
	callTimeout     = 30 * time.Second
	maxResponseBody = 10 << 20
)

// CertificateSource returns the client certificate for each new connection, for example from cds.WatchCertificateFiles.
type CertificateSource interface {
	GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error)
}

type Config struct {
	SoftwareProductID    string
	DataRecipientBrandID string
	// RegisterPublicBaseURI and RegisterSecureBaseURI have no trailing slash, for example https://register:8081.
	RegisterPublicBaseURI string
	RegisterSecureBaseURI string
	// SigningKeys returns the public keys of the JWKS. The first key signs.
	SigningKeys       []authserver.SigningKey
	ClientCertificate CertificateSource
	// CDRCAs is the only trust for an mTLS call.
	CDRCAs *x509.CertPool
	// PublicRoots is the only trust for a TLS call with no client certificate. Nil is the roots of the system.
	PublicRoots *x509.CertPool
}

type Client struct {
	cfg    Config
	mutual *http.Client
	public *http.Client
	now    func() time.Time

	tokenMu sync.Mutex
	token   registerToken

	providers providerCache
	jwks      jwksCache
}

func New(cfg Config) (*Client, error) {
	return newClient(cfg, otel.GetTracerProvider(), time.Now)
}

func newClient(cfg Config, tp trace.TracerProvider, now func() time.Time) (*Client, error) {
	if err := checkConfig(cfg); err != nil {
		return nil, err
	}

	mutual := tlsConfig(cfg.CDRCAs)
	mutual.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		return cfg.ClientCertificate.GetCertificate(nil)
	}

	return &Client{
		cfg:       cfg,
		mutual:    httpClient(mutual, tp),
		public:    httpClient(tlsConfig(cfg.PublicRoots), tp),
		now:       now,
		providers: providerCache{entries: map[string]*providerEntry{}},
		jwks:      jwksCache{entries: map[string]*jwksEntry{}},
	}, nil
}

func checkConfig(cfg Config) error {
	var errs []error

	for name, value := range map[string]string{
		"SoftwareProductID": cfg.SoftwareProductID, "DataRecipientBrandID": cfg.DataRecipientBrandID,
	} {
		if value == "" {
			errs = append(errs, fmt.Errorf("cdrclient: %s is required", name))
		}
	}

	for name, value := range map[string]string{
		"RegisterPublicBaseURI": cfg.RegisterPublicBaseURI, "RegisterSecureBaseURI": cfg.RegisterSecureBaseURI,
	} {
		if u, err := url.Parse(value); err != nil || u.Scheme != "https" || u.Host == "" ||
			strings.HasSuffix(value, "/") {
			errs = append(errs, fmt.Errorf("cdrclient: %s must be an https URI with no trailing slash", name))
		}
	}

	if cfg.ClientCertificate == nil || cfg.CDRCAs == nil {
		errs = append(errs, errors.New("cdrclient: ClientCertificate and CDRCAs are required"))
	}

	errs = append(errs, checkSigningKeys(cfg.SigningKeys))

	return errors.Join(errs...)
}

func tlsConfig(roots *x509.CertPool) *tls.Config {
	return &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12, CipherSuites: cds.CipherSuites()}
}

func httpClient(cfg *tls.Config, tp trace.TracerProvider) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone() //nolint:forcetypeassert // a standard library type
	transport.TLSClientConfig = cfg

	return &http.Client{
		Transport: otelhttp.NewTransport(annotate{next: transport}, otelhttp.WithTracerProvider(tp)),
		Timeout:   callTimeout,
		// The library returns a redirect to the service as an error, because a redirect can send a token or an
		// assertion to a host that the configuration did not name.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
