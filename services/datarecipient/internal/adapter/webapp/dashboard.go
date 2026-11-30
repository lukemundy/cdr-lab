package webapp

import (
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type dashboardBody struct {
	Consents []dashboardConsentBody `json:"consents"`
}

type dashboardConsentBody struct {
	ConsentID         string            `json:"consentId"`
	BankBrandID       string            `json:"bankBrandId"`
	BrandName         string            `json:"brandName"`
	LogoPath          string            `json:"logoPath,omitempty"`
	Status            app.ConsentStatus `json:"status"`
	GivenAt           time.Time         `json:"givenAt"`
	SharingDays       int               `json:"sharingDays"`
	ConsentVersion    int               `json:"consentVersion"`
	ExpiresAt         *time.Time        `json:"expiresAt,omitempty"`
	EndedAt           *time.Time        `json:"endedAt,omitempty"`
	CollectionEndedAt *time.Time        `json:"collectionEndedAt,omitempty"`
	DataDeletedAt     *time.Time        `json:"dataDeletedAt,omitempty"`
	DataClusters      []dataClusterBody `json:"dataClusters"`
}

type dataClusterBody struct {
	Scope            string     `json:"scope"`
	FirstCollectedAt *time.Time `json:"firstCollectedAt,omitempty"`
	LastCollectedAt  *time.Time `json:"lastCollectedAt,omitempty"`
	Collections      int        `json:"collections"`
}

func listConsents(consents Consents, banks Banks, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		view, err := consents.Dashboard(r.Context(), memberID)
		if err != nil {
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get your data sharing. Try again in a few minutes.")

			return
		}

		recordDashboardUse(r, view.UseError)

		offered := offeredBanks(banks)
		body := dashboardBody{Consents: make([]dashboardConsentBody, 0, len(view.Consents))}

		for _, c := range view.Consents {
			body.Consents = append(body.Consents, dashboardConsentOf(c, offered))
		}

		jsonhttp.Write(w, http.StatusOK, body)
	}
}

// recordDashboardUse keeps the response, because access to the dashboard is more important than a 90-day notification
// that is not necessary (services/datarecipient/design/notifications.md, DR-1278).
func recordDashboardUse(r *http.Request, err error) {
	if err == nil {
		return
	}

	trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.dashboard_use.outcome", "failed"))
	slog.WarnContext(r.Context(), "the use of the dashboard was not recorded", "error.type", problem.ErrorTypes(err))
}

// dashboardConsentOf gives each data cluster the same collections, because each successful run gets each data cluster
// of the consent.
func dashboardConsentOf(c app.ConsentSummary, offered map[string]app.SelectableBank) dashboardConsentBody {
	body := dashboardConsentBody{
		ConsentID: c.ConsentID, BankBrandID: c.BankBrandID, BrandName: unknownBankName, Status: c.Status,
		GivenAt: c.GivenAt, SharingDays: c.SharingDays, ConsentVersion: c.ConsentVersion, ExpiresAt: c.ExpiresAt,
		EndedAt: c.EndedAt, CollectionEndedAt: c.CollectionEndedAt, DataDeletedAt: c.DataDeletedAt,
	}

	if bank, ok := offered[c.BankBrandID]; ok {
		body.BrandName = bank.Name
		if bank.HasLogo {
			body.LogoPath = logoPathPrefix + bank.BrandID
		}
	}

	scopes := []string{domain.ScopeAccountsBasic}
	if c.TransactionsShared {
		scopes = append(scopes, domain.ScopeTransactions)
	}

	for _, scope := range scopes {
		body.DataClusters = append(body.DataClusters, dataClusterBody{
			Scope: scope, FirstCollectedAt: c.FirstCollectedAt, LastCollectedAt: c.LastCollectedAt,
			Collections: c.Collections,
		})
	}

	return body
}
