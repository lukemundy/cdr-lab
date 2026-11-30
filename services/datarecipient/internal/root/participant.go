package root

import (
	"context"
	"crypto/x509"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/authserver/jtistore"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/pkg/platform/jobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/bankdata"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banklogo"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banknotice"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/collectionjobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/publicapi"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/registerclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/registrationstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/signingkeystore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	// The web app serves the callback of the authorisation flows.
	callbackPath = "/connect/callback"
	// noticeJTITable keeps the JWT IDs of the notices of the banks
	// (services/datarecipient/design/arrangement-revocation.md, DR-1224).
	noticeJTITable = "consumed_notice_jtis"
)

type participant struct {
	cdr           *cdrclient.Client
	registrations *app.Registrations
	participation *app.Participation
	logos         *app.BankLogos
	consents      app.Consents
	consentEnds   app.ConsentEnds
	notifications app.Notifications
	collections   app.Collections
	schedule      app.CollectionSchedule
	noticeJWTs    *banknotice.Verifier
}

func newParticipant(ctx context.Context, pool *pgxpool.Pool, cfg config, mailer smtpmail.Mailer) (participant, error) {
	keys := signingkeystore.New(pool)
	if err := keys.EnsureSigningKey(ctx); err != nil {
		return participant{}, fmt.Errorf("create the signing key: %w", err)
	}

	signingKeys, err := keys.SigningKeys(ctx)
	if err != nil {
		return participant{}, fmt.Errorf("read the signing keys: %w", err)
	}

	bundle, err := cds.LoadCABundle(cfg.participant.cdrCABundle)
	if err != nil {
		return participant{}, err
	}

	cdrCAs := x509.NewCertPool()
	for _, cert := range bundle {
		cdrCAs.AddCert(cert)
	}

	clientCert, err := cfg.participant.clientCert.watch(ctx, "client")
	if err != nil {
		return participant{}, err
	}

	cdr, err := cdrclient.New(cdrclient.Config{
		SoftwareProductID:     cfg.participant.softwareProductID,
		DataRecipientBrandID:  cfg.brandID,
		RegisterPublicBaseURI: cfg.participant.registerPublicBaseURI,
		RegisterSecureBaseURI: cfg.participant.registerSecureBaseURI,
		SigningKeys:           signingKeys,
		ClientCertificate:     clientCert,
		CDRCAs:                cdrCAs,
	})
	if err != nil {
		return participant{}, err
	}

	registrations := app.NewRegistrations(registrationstore.New(pool), cdr, cfg.webAppBaseURI+callbackPath)
	// SSL_CERT_FILE gives the public CA of the deployment as the system roots, as for the public calls of cdrclient.
	logos := app.NewBankLogos(banklogo.Source{Client: banklogo.NewClient(nil)})

	participation := app.NewParticipation(
		registerclient.Client{CDR: cdr}, cfg.brandID, cfg.participant.registerCacheInterval,
		app.AfterRefresh{Name: "register at each bank", Run: registrations.EnsureEach},
		app.AfterRefresh{Name: "copy the logo of each bank", Run: logos.Copy},
	)
	// The projections insert the first collection run of each connection before the workers exist.
	inserter, err := jobs.NewInsertOnlyClient(pool)
	if err != nil {
		return participant{}, fmt.Errorf("create the job client of the projections: %w", err)
	}

	runs := collectionjobs.Inserter{Client: inserter}
	consents := consentstore.New(pool)
	events := eventstore.New(pool, consentstore.Projections(runs)...)
	sender := newNotifications(pool, cfg, events, participation, mailer)
	ends := app.ConsentEnds{
		Store: events, Ends: consents, Flows: consents, Banks: participation, Registrations: registrations,
		CDR: cdr, Notices: consents, Receipts: sender, Now: time.Now,
	}
	// SSL_CERT_FILE gives the public CA of the deployment as the system roots, as for the logos (DR-1226).
	noticeJWTs := banknotice.New(
		participation, jtistore.New(pool, noticeJTITable, 0),
		func() string {
			return strings.TrimSuffix(participation.RecipientBaseURI(), "/") + publicapi.RevocationPath
		},
		authserver.NewJWKSClient(otelhttp.NewTransport(http.DefaultTransport)), time.Now,
	)

	return participant{
		cdr:           cdr,
		registrations: registrations,
		participation: participation,
		logos:         logos,
		consents: app.Consents{
			Store: events, Flows: consents, Tokens: consents,
			Connections: consents, Banks: participation, Registrations: registrations, CDR: cdr, Runs: runs,
			Withdrawals: ends, Receipts: sender, DashboardUses: consents, RedirectURI: cfg.webAppBaseURI + callbackPath,
			NewID: uuid.NewString, Now: time.Now,
		},
		consentEnds:   ends,
		notifications: sender,
		collections: app.Collections{
			Store: events, Banks: participation, Registrations: registrations, Tokens: consents, Refresher: cdr,
			SignIns: memberstore.New(pool), Bank: bankdata.Client{CDR: cdr}, Collected: consents, Now: time.Now,
			Wait: wait,
		},
		schedule:   app.CollectionSchedule{Connections: consents, Runs: runs, Now: time.Now},
		noticeJWTs: noticeJWTs,
	}, nil
}

// newNotifications sends the CDR receipts and the 90-day notifications with the mailer of the sign-up emails
// (services/datarecipient/design/notifications.md).
func newNotifications(
	pool *pgxpool.Pool,
	cfg config,
	events eventsourcing.Store,
	participation *app.Participation,
	mailer smtpmail.Mailer,
) app.Notifications {
	return app.Notifications{
		Store: events, Due: consentstore.New(pool), NinetyDay: consentstore.New(pool),
		Members: memberstore.New(pool), Mail: smtpmail.Notifier{Mailer: mailer}, Brands: participation,
		Accreditation: participation,
		Emails: domain.EmailContext{
			BrandName: cfg.brand.Name, BaseURI: cfg.webAppBaseURI, ContactAddress: cfg.contactEmail,
		},
		Now: time.Now,
	}
}

func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (p participant) ports(cfg config) participantPorts {
	return participantPorts{
		JWKS:        func() any { return p.cdr.JWKS() },
		RedirectURI: cfg.webAppBaseURI + callbackPath,
		Ready:       p.participation.Ready,
		Banks:       app.BankSelection{Participation: p.participation, Logos: p.logos},
		Consents:    p.consents,
		Withdrawals: p.consentEnds,
		NoticeJWTs:  p.noticeJWTs,
		Notices:     p.consentEnds,
	}
}

// participantPorts are the parts of the participant that the listeners serve.
type participantPorts struct {
	JWKS        func() any
	RedirectURI string
	Ready       func(context.Context) error
	Banks       app.BankSelection
	Consents    app.Consents
	Withdrawals app.ConsentEnds
	NoticeJWTs  publicapi.NoticeJWTs
	Notices     publicapi.Notices
}
