package root

import (
	"context"
	"crypto/rand"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/httproute"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/pkg/platform/telemetry"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/argon2id"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

func newListeners(
	ctx context.Context, pool *pgxpool.Pool, cfg config, signUps app.SignUps,
) ([]httpserver.Listener, error) {
	cert, err := cfg.webAppCert.watch(ctx, "web app")
	if err != nil {
		return nil, err
	}

	return listeners(pool, cfg, cert, webapp.UI(), signUps)
}

// newSignUps connects the sign-up to the database and to the mail server of the configuration.
func newSignUps(pool *pgxpool.Pool, cfg config) (app.SignUps, error) {
	header, headerText := smtpmail.HeaderColours(cfg.brand.Colours)

	mailer, err := smtpmail.New(cfg.mail, smtpmail.Brand{
		Name: cfg.brand.Name, Logo: cfg.brand.LogoPNG, Header: header, HeaderText: headerText,
	})
	if err != nil {
		return app.SignUps{}, fmt.Errorf("create the mailer: %w", err)
	}

	return app.SignUps{
		Members: memberstore.New(pool), Mail: mailer, Hasher: argon2id.Hasher{},
		BrandName: cfg.brand.Name, BaseURI: cfg.webAppBaseURI,
		Now:    time.Now,
		Random: func(b []byte) { _, _ = rand.Read(b) },
	}, nil
}

// listeners has the internal listener, which serves only the health probes, and the web app listener.
func listeners(
	pool *pgxpool.Pool, cfg config, cert *cds.ServerCertificate, ui fs.FS, signUps app.SignUps,
) ([]httpserver.Listener, error) {
	internal := http.NewServeMux()
	httpserver.RegisterProbes(internal, pool.Ping)

	web := http.NewServeMux()
	if err := webapp.Register(web, ui, cfg.webAppHosts, webapp.Ports{
		BrandFiles:  func(routes *httproute.Routes) { cfg.brand.RegisterWebApp(routes) },
		BrandName:   cfg.brand.Name,
		BrandPhotos: cfg.brand.Photos(),
		SignUps:     signUps,
	}); err != nil {
		return nil, fmt.Errorf("serve the web app: %w", err)
	}

	return []httpserver.Listener{
		{Port: internalPort, Handler: telemetry.NewHTTPHandler(internal)},
		// The web app has the TLS rules of a public listener, with a certificate from the public CA.
		{Port: webAppPort, Handler: telemetry.NewHTTPHandler(web), TLSConfig: cds.TLSConfig(cert)},
	}, nil
}
