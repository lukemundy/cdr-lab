package root

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/platform/httproute"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/pkg/platform/telemetry"
	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/argon2id"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func newListeners(ctx context.Context, pool *pgxpool.Pool, cfg config, cases useCases) ([]httpserver.Listener, error) {
	cert, err := cfg.webAppCert.watch(ctx, "web app")
	if err != nil {
		return nil, err
	}

	return listeners(pool, cfg, cert, webapp.UI(), cases)
}

// useCases share one store of members, one mailer and one store of sessions.
type useCases struct {
	signUps       app.SignUps
	signIns       app.SignIns
	resets        app.PasswordResets
	sessions      *websession.Store[int64]
	memberDetails app.MemberDetails
}

// newUseCases connects the use cases to the database and to the mail server of the configuration.
func newUseCases(pool *pgxpool.Pool, cfg config) (useCases, error) {
	header, headerText := smtpmail.HeaderColours(cfg.brand.Colours)

	mailer, err := smtpmail.New(cfg.mail, smtpmail.Brand{
		Name: cfg.brand.Name, Logo: cfg.brand.LogoPNG, Header: header, HeaderText: headerText,
	})
	if err != nil {
		return useCases{}, fmt.Errorf("create the mailer: %w", err)
	}

	hasher := argon2id.Hasher{}

	dummy := make([]byte, domain.TokenBytes)
	_, _ = rand.Read(dummy)

	dummyHash, err := hasher.Hash(hex.EncodeToString(dummy))
	if err != nil {
		return useCases{}, fmt.Errorf("hash the dummy password: %w", err)
	}

	members := memberstore.New(pool)
	sessions := websession.NewStore[int64](webapp.MaxSessions, webapp.SessionLifetime, time.Now)
	random := func(b []byte) { _, _ = rand.Read(b) }

	return useCases{
		signUps: app.SignUps{
			Members: members, Mail: mailer, Hasher: hasher, BrandName: cfg.brand.Name, BaseURI: cfg.webAppBaseURI,
			Now: time.Now, Random: random,
		},
		signIns: app.SignIns{Members: members, Hasher: hasher, DummyHash: dummyHash},
		resets: app.PasswordResets{
			Members: members, Mail: mailer, Hasher: hasher, Sessions: sessions,
			BrandName: cfg.brand.Name, BaseURI: cfg.webAppBaseURI, Now: time.Now, Random: random,
		},
		sessions:      sessions,
		memberDetails: app.MemberDetails{Store: members, Now: time.Now},
	}, nil
}

// listeners has the internal listener, which serves only the health probes, and the web app listener.
func listeners(
	pool *pgxpool.Pool, cfg config, cert *cds.ServerCertificate, ui fs.FS, cases useCases,
) ([]httpserver.Listener, error) {
	internal := http.NewServeMux()
	httpserver.RegisterProbes(internal, pool.Ping)

	web := http.NewServeMux()
	if err := webapp.Register(web, ui, cfg.webAppHosts, webapp.Ports{
		BrandFiles:    func(routes *httproute.Routes) { cfg.brand.RegisterWebApp(routes) },
		BrandName:     cfg.brand.Name,
		BrandPhotos:   cfg.brand.Photos(),
		SignUps:       cases.signUps,
		SignIns:       cases.signIns,
		Resets:        cases.resets,
		Sessions:      cases.sessions,
		BrandID:       cfg.brandID,
		MemberDetails: cases.memberDetails,
	}); err != nil {
		return nil, fmt.Errorf("serve the web app: %w", err)
	}

	return []httpserver.Listener{
		{Port: internalPort, Handler: telemetry.NewHTTPHandler(internal)},
		// The web app has the TLS rules of a public listener, with a certificate from the public CA.
		{Port: webAppPort, Handler: telemetry.NewHTTPHandler(web), TLSConfig: cds.TLSConfig(cert)},
	}, nil
}
