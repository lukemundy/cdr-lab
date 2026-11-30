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
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/publicapi"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/webapp"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func newListeners(
	ctx context.Context, pool *pgxpool.Pool, cfg config, cases useCases, p participantPorts,
) ([]httpserver.Listener, error) {
	webAppCert, err := cfg.webAppCert.watch(ctx, "web app")
	if err != nil {
		return nil, err
	}

	publicCert, err := cfg.participant.publicCert.watch(ctx, "public")
	if err != nil {
		return nil, err
	}

	return listeners(pool, cfg, listenerCertificates{webApp: webAppCert, public: publicCert}, webapp.UI(), cases, p)
}

type listenerCertificates struct{ webApp, public *cds.ServerCertificate }

// useCases share one store of members, one mailer and one store of sessions.
type useCases struct {
	signUps       app.SignUps
	signIns       app.SignIns
	resets        app.PasswordResets
	sessions      *websession.Store[int64]
	memberDetails app.MemberDetails
	mailer        smtpmail.Mailer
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
		signIns: app.SignIns{Members: members, Hasher: hasher, DummyHash: dummyHash, Now: time.Now},
		resets: app.PasswordResets{
			Members: members, Mail: mailer, Hasher: hasher, Sessions: sessions,
			BrandName: cfg.brand.Name, BaseURI: cfg.webAppBaseURI, Now: time.Now, Random: random,
		},
		sessions:      sessions,
		memberDetails: app.MemberDetails{Store: members, Now: time.Now},
		mailer:        mailer,
	}, nil
}

// listeners has the internal listener, which serves only the health probes, the web app listener and the public
// listener.
func listeners(
	pool *pgxpool.Pool, cfg config, certs listenerCertificates, ui fs.FS, cases useCases, p participantPorts,
) ([]httpserver.Listener, error) {
	internal := http.NewServeMux()
	httpserver.RegisterProbes(internal, func(ctx context.Context) error {
		if err := pool.Ping(ctx); err != nil {
			return err
		}

		return p.Ready(ctx)
	})

	public := http.NewServeMux()
	publicapi.Register(public, publicapi.Ports{
		JWKS: p.JWKS, RedirectURI: p.RedirectURI, NoticeJWTs: p.NoticeJWTs, Notices: p.Notices,
	})

	web := http.NewServeMux()
	if err := webapp.Register(web, ui, cfg.webAppHosts, webapp.Ports{
		BrandFiles:    func(routes *httproute.Routes) { cfg.brand.RegisterWebApp(routes) },
		BrandName:     cfg.brand.Name,
		BrandPhotos:   cfg.brand.Photos(),
		ContactEmail:  cfg.contactEmail,
		CDRPolicyURL:  cfg.webAppBaseURI + "/cdr-policy",
		SignUps:       cases.signUps,
		SignIns:       cases.signIns,
		Resets:        cases.resets,
		Sessions:      cases.sessions,
		BrandID:       cfg.brandID,
		MemberDetails: cases.memberDetails,
		Banks:         p.Banks,
		Consents:      p.Consents,
		Withdrawals:   p.Withdrawals,
	}); err != nil {
		return nil, fmt.Errorf("serve the web app: %w", err)
	}

	return []httpserver.Listener{
		{Port: internalPort, Handler: telemetry.NewHTTPHandler(internal)},
		// The web app has the TLS rules of a public listener, with a certificate from the public CA.
		{Port: webAppPort, Handler: telemetry.NewHTTPHandler(web), TLSConfig: cds.TLSConfig(certs.webApp)},
		// The public listener requests no client certificate.
		{Port: publicPort, Handler: telemetry.NewHTTPHandler(public), TLSConfig: cds.TLSConfig(certs.public)},
	}, nil
}
