package webapp

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	bankNotAvailable = "We cannot connect this bank now. Try again later."
	callbackNotValid = "This link does not work. It is not valid, it was used, or it is older than 30 minutes. " +
		"Connect your bank again."
	// unknownBankName names the bank of a connection when the Register no longer offers it.
	unknownBankName = "Your bank"
)

type Consents interface {
	Give(ctx context.Context, memberID int64, customer cdrclient.CustomerPresent, form domain.ConsentForm) (
		string, error)
	Start(ctx context.Context, session app.Session, consentID string) (string, error)
	Complete(ctx context.Context, session app.Session, response string) (app.CallbackResult, error)
	ConnectionsOf(ctx context.Context, memberID int64) ([]app.Connection, error)
	Dashboard(ctx context.Context, memberID int64) (app.DashboardView, error)
	Records(ctx context.Context, memberID int64) (app.RecordsCopy, error)
	RequestRun(ctx context.Context, memberID int64, consentID string, customer cdrclient.CustomerPresent, full bool) (
		app.MemberRun, error)
	Account(ctx context.Context, memberID int64, accountID string) (app.AccountView, error)
	Transactions(ctx context.Context, memberID int64, accountID string, page app.PageRequest) (
		app.TransactionPage, error)
}

type consentRequest struct {
	BankBrandID       string `json:"bankBrandId"`
	Transactions      bool   `json:"transactions"`
	SharingPeriodDays int    `json:"sharingPeriodDays"`
	ConsentVersion    int    `json:"consentVersion"`
	ReplacesConsentID string `json:"replacesConsentId"`
}

type consentBody struct {
	ConsentID string `json:"consentId"`
}

type authorisationBody struct {
	AuthorisationURL string `json:"authorisationUrl"`
}

type callbackRequest struct {
	Response string `json:"response"`
}

type callbackBody struct {
	Outcome     app.CallbackOutcome `json:"outcome"`
	BankBrandID string              `json:"bankBrandId"`
}

type connectionBody struct {
	ConsentID   string    `json:"consentId"`
	BankBrandID string    `json:"bankBrandId"`
	BrandName   string    `json:"brandName"`
	LogoPath    string    `json:"logoPath,omitempty"`
	ConnectedAt time.Time `json:"connectedAt"`
	ExpiresAt   time.Time `json:"expiresAt"`
	// LastCollectedAt is absent while the first run is in progress.
	LastCollectedAt    *time.Time    `json:"lastCollectedAt,omitempty"`
	LastRunAt          *time.Time    `json:"lastRunAt,omitempty"`
	Collecting         bool          `json:"collecting"`
	NeedsAttention     bool          `json:"needsAttention"`
	EndedByBank        bool          `json:"endedByBank"`
	LastRunFailed      bool          `json:"lastRunFailed"`
	TransactionsShared bool          `json:"transactionsShared"`
	Accounts           []accountBody `json:"accounts"`
}

type collectionRunBody struct {
	Started     bool       `json:"started"`
	AvailableAt *time.Time `json:"availableAt,omitempty"`
}

type connectionsBody struct {
	Connections []connectionBody `json:"connections"`
}

func giveConsent(consents Consents, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		var body consentRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &body); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		consentID, err := consents.Give(r.Context(), memberID, customerOf(r), domain.ConsentForm{
			BankBrandID: body.BankBrandID, Transactions: body.Transactions, SharingPeriodDays: body.SharingPeriodDays,
			ConsentVersion: body.ConsentVersion, ReplacesConsentID: body.ReplacesConsentID,
		})

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			jsonhttp.Write(w, http.StatusCreated, consentBody{ConsentID: consentID})
		case writeValidation(w, r, err):
		case errors.Is(err, app.ErrBankNotOffered):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, "We cannot connect this bank.")
		case errors.Is(err, app.ErrNotReplaceable):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, "We cannot find the connection to replace. Go back to your banks.")
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not record your consent. Try again in a few minutes.")
		}
	}
}

func startAuthorisation(consents Consents, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := memberWithDetails(w, r, s, details); !ok {
			return
		}

		session, _ := s.session(r)

		url, err := consents.Start(r.Context(), session, r.PathValue("consentId"))

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			jsonhttp.Write(w, http.StatusOK, authorisationBody{AuthorisationURL: url})
		case errors.Is(err, domain.ErrConsentNotFound):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, "We cannot find this consent. Connect your bank again.")
		case errors.Is(err, app.ErrBankNotAvailable):
			failed(r, err)
			problem.Write(w, http.StatusServiceUnavailable, bankNotAvailable)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, bankNotAvailable)
		}
	}
}

// completeAuthorisation needs only the session that started the flow, so a member with no session signs in again.
func completeAuthorisation(consents Consents, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := s.session(r)
		if !ok {
			setOutcome(r, outcomeRefused)
			s.refuse(w, r)

			return
		}

		var body callbackRequest
		if err := jsonhttp.Decode(http.MaxBytesReader(w, r.Body, maxBodyBytes), &body); err != nil {
			setOutcome(r, outcomeRefused)
			problem.WriteBodyRefusal(w, err, badBody)

			return
		}

		result, err := consents.Complete(r.Context(), session, body.Response)

		switch {
		case err == nil:
			setOutcome(r, outcomeSucceeded)
			recordReceipt(r, result.ReceiptError)

			if result.Withdrawal != (app.WithdrawalResult{}) {
				recordWithdrawal(r, domain.WithdrawnByReplacement, result.Withdrawal)
			}

			jsonhttp.Write(w, http.StatusOK, callbackBody{Outcome: result.Outcome, BankBrandID: result.BankBrandID})
		case errors.Is(err, app.ErrInvalidCallback):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusBadRequest, callbackNotValid)
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not connect your bank. Try again in a few minutes.")
		}
	}
}

func listConnections(consents Consents, banks Banks, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		connections, err := consents.ConnectionsOf(r.Context(), memberID)
		if err != nil {
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get your banks. Try again in a few minutes.")

			return
		}

		offered := offeredBanks(banks)
		body := connectionsBody{Connections: []connectionBody{}}

		for _, c := range connections {
			body.Connections = append(body.Connections, connectionOf(c, offered))
		}

		jsonhttp.Write(w, http.StatusOK, body)
	}
}

func requestCollectionRun(consents Consents, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		run, err := consents.RequestRun(r.Context(), memberID, r.PathValue("consentId"), customerOf(r),
			r.URL.Query().Get("window") == "full")

		switch {
		case err == nil && run.Started:
			setOutcome(r, outcomeSucceeded)
			jsonhttp.Write(w, http.StatusAccepted, collectionRunBody{Started: true})
		case err == nil:
			setOutcome(r, outcomeRefused)

			body := collectionRunBody{}
			if !run.AvailableAt.IsZero() {
				body.AvailableAt = &run.AvailableAt
			}

			jsonhttp.Write(w, http.StatusOK, body)
		case errors.Is(err, domain.ErrConsentNotFound):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusNotFound, "We cannot find this bank. Go back to your banks.")
		case errors.Is(err, app.ErrNeedsAttention):
			setOutcome(r, outcomeRefused)
			problem.Write(w, http.StatusConflict, "The bank stopped the sharing. Connect the bank again.")
		default:
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get new data. Try again in a few minutes.")
		}
	}
}

// customerOf gives the values of the request of the member for a call to a bank that the member is present for.
func customerOf(r *http.Request) cdrclient.CustomerPresent {
	return cdrclient.CustomerPresent{
		IPAddress: clientIP(r), UserAgent: r.UserAgent(), Accept: r.Header.Get("Accept"),
		AcceptLanguage: r.Header.Get("Accept-Language"),
	}
}

// clientIP is the address of the peer. Behind a gateway of a cluster, it is the address of the gateway.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}
