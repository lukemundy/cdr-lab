package root

import (
	"context"
	"crypto/x509"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banklogo"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/registerclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/registrationstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/signingkeystore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// The web app serves the callback of the authorisation flows.
const callbackPath = "/connect/callback"

type participant struct {
	cdr           *cdrclient.Client
	registrations *app.Registrations
	participation *app.Participation
	logos         *app.BankLogos
	consents      app.Consents
	consentEnds   app.ConsentEnds
}

func newParticipant(ctx context.Context, pool *pgxpool.Pool, cfg config) (participant, error) {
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
	consents := consentstore.New(pool)
	events := eventstore.New(pool, consentstore.Projections()...)

	return participant{
		cdr:           cdr,
		registrations: registrations,
		participation: participation,
		logos:         logos,
		consents: app.Consents{
			Store: events, Flows: consents, Tokens: consents,
			Connections: consents, Banks: participation, Registrations: registrations, CDR: cdr,
			RedirectURI: cfg.webAppBaseURI + callbackPath, NewID: uuid.NewString, Now: time.Now,
		},
		consentEnds: app.ConsentEnds{Store: events, Ends: consents, Flows: consents, Now: time.Now},
	}, nil
}

func (p participant) ports(cfg config) participantPorts {
	return participantPorts{
		JWKS:        func() any { return p.cdr.JWKS() },
		RedirectURI: cfg.webAppBaseURI + callbackPath,
		Ready:       p.participation.Ready,
		Banks:       app.BankSelection{Participation: p.participation, Logos: p.logos},
		Consents:    p.consents,
	}
}

// participantPorts are the parts of the participant that the listeners serve.
type participantPorts struct {
	JWKS        func() any
	RedirectURI string
	Ready       func(context.Context) error
	Banks       app.BankSelection
	Consents    app.Consents
}
