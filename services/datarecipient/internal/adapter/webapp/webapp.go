// Package webapp serves the web app of the data recipient: the embedded web UI and its API, on the web app listener.
//
// The specification is services/datarecipient/design/web-app.md.
package webapp

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/lukemundy/cdr-lab/pkg/platform/consolehttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/httproute"
	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
)

// The data recipient image copies the build of web/apps/datarecipient-app into dist, so a plain Go build has no UI.
//
//go:embed all:dist
var dist embed.FS

// Settings has no EnabledEnv, because the web app is always on. Use LoadAllowedHosts, not LoadConfig.
var Settings = consolehttp.Settings{
	Name:            "web app",
	AllowedHostsEnv: "WEB_APP_ALLOWED_HOSTS",
	ExampleHost:     "localhost:8585",
}

func UI() fs.FS {
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}

	return ui
}

type Ports struct {
	// BrandFiles adds the stylesheet, the logo, the mark and the photos of the brand; a test can leave it nil.
	BrandFiles  func(*httproute.Routes)
	BrandName   string
	BrandPhotos []string
	// ContactEmail is the address for a withdrawal of a consent and for a request for copies of records.
	ContactEmail string
	// CDRPolicyURL is the absolute URL of the CDR policy page of the web app, for the copy of the records.
	CDRPolicyURL string
	// SignUps is the sign-up and the verification of the email address; a test can leave it nil.
	SignUps SignUps
	// SignIns is the sign-in; a test can leave it nil. The session routes then have no handler.
	SignIns SignIns
	// Resets is the password reset; a test can leave it nil.
	Resets Resets
	// Sessions has the sessions of the members. The password reset ends them too.
	Sessions *websession.Store[int64]
	// BrandID is the brand ID of the instance, which names the session cookie.
	BrandID string
	// MemberDetails is the read and the save of the member details; a test can leave it nil. The routes need
	// SignIns too.
	MemberDetails MemberDetails
	// Banks is the bank selection; a test can leave it nil. The bank list needs SignIns and MemberDetails too.
	Banks Banks
	// Consents is the consent and the authorisation flow; a test can leave it nil. Its routes need Banks too.
	Consents Consents
	// Withdrawals is the withdrawal of a consent; a test can leave it nil. Its route needs Consents too.
	Withdrawals Withdrawals
}

// Register returns an error when ui has no build of the UI or allowedHosts is empty.
func Register(mux *http.ServeMux, ui fs.FS, allowedHosts []string, ports Ports) error {
	return Settings.Register(mux, ui, allowedHosts, func(routes *httproute.Routes) {
		if ports.BrandFiles != nil {
			ports.BrandFiles(routes)
		}

		routes.Handle("GET /api/brand", brand(ports))

		if ports.Banks != nil {
			routes.Handle("GET "+logoPathPrefix+"{bankBrandId}", bankLogo(ports.Banks))
		}

		if ports.SignUps != nil {
			routes.Handle("POST /api/sign-ups", signUp(ports.SignUps))
			routes.Handle("POST /api/sign-ups/verification", verify(ports.SignUps))
		}

		if ports.SignIns != nil {
			s := newSessions(ports.Sessions, ports.BrandID)
			routes.Handle("POST /api/session", signIn(ports.SignIns, s))
			routes.Handle("GET /api/session", readSession(s))
			routes.Handle("DELETE /api/session", signOut(s))

			if ports.MemberDetails != nil {
				routes.Handle("GET /api/member-details", readMemberDetails(ports.MemberDetails, s))
				routes.Handle("PUT /api/member-details", saveMemberDetails(ports.MemberDetails, s))
			}

			if ports.MemberDetails != nil && ports.Banks != nil {
				routes.Handle("GET /api/banks", listBanks(ports.Banks, ports.MemberDetails, s))
			}

			if ports.MemberDetails != nil && ports.Banks != nil && ports.Consents != nil {
				routes.Handle("POST /api/consents", giveConsent(ports.Consents, ports.MemberDetails, s))
				routes.Handle("POST /api/consents/{consentId}/authorisation",
					startAuthorisation(ports.Consents, ports.MemberDetails, s))
				routes.Handle("POST /api/authorisation-responses", completeAuthorisation(ports.Consents, s))
				routes.Handle("GET /api/connections",
					listConnections(ports.Consents, ports.Banks, ports.MemberDetails, s))
				routes.Handle("GET /api/consents", listConsents(ports.Consents, ports.Banks, ports.MemberDetails, s))
				routes.Handle("GET /api/records", copyOfRecords(ports, ports.MemberDetails, s))
				routes.Handle("POST /api/connections/{consentId}/collection-runs",
					requestCollectionRun(ports.Consents, ports.MemberDetails, s))
				routes.Handle("GET /api/accounts/{accountId}",
					readAccount(ports.Consents, ports.Banks, ports.MemberDetails, s))
				routes.Handle("GET /api/accounts/{accountId}/transactions",
					listTransactions(ports.Consents, ports.MemberDetails, s))

				if ports.Withdrawals != nil {
					routes.Handle("POST /api/consents/{consentId}/withdrawal",
						withdrawConsent(ports.Withdrawals, ports.MemberDetails, s))
				}
			}
		}

		if ports.Resets != nil {
			routes.Handle("POST /api/password-resets", requestReset(ports.Resets))
			routes.Handle("POST /api/password-resets/confirmation", reset(ports.Resets))
		}
	})
}

type brandBody struct {
	BrandName    string   `json:"brandName"`
	Photos       []string `json:"photos"`
	ContactEmail string   `json:"contactEmail"`
}

func brand(ports Ports) http.Handler {
	body := brandBody{
		BrandName: ports.BrandName, Photos: append([]string{}, ports.BrandPhotos...), ContactEmail: ports.ContactEmail,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		jsonhttp.Write(w, http.StatusOK, body)
	})
}
