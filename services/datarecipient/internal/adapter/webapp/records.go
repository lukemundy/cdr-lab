package webapp

import (
	"mime"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// recordsFormatVersion is the version of the format of the copy of the records
// (services/datarecipient/design/copy-of-the-records.md, DR-1313).
const recordsFormatVersion = 1

// noContent is the content of a record that the brand does not keep (DR-1329 to DR-1331).
const noContent = "None"

type recordsBody struct {
	FormatVersion        int                   `json:"formatVersion"`
	BrandName            string                `json:"brandName"`
	AccreditationNumber  string                `json:"accreditationNumber"`
	CreatedAt            time.Time             `json:"createdAt"`
	Consents             []recordsConsentBody  `json:"consents"`
	RecordsWithNoContent []noContentRecordBody `json:"recordsWithNoContent"`
}

type recordsConsentBody struct {
	ConsentID        string            `json:"consentId"`
	BankBrandID      string            `json:"bankBrandId"`
	BankName         string            `json:"bankName,omitempty"`
	Scopes           []string          `json:"scopes"`
	DataClusters     []clusterTextBody `json:"dataClusters"`
	Use              string            `json:"use"`
	SharingDays      int               `json:"sharingDays"`
	SharingPeriod    string            `json:"sharingPeriod"`
	ConsentVersion   int               `json:"consentVersion"`
	CDRArrangementID string            `json:"cdrArrangementId,omitempty"`
	Status           app.ConsentStatus `json:"status"`
	StatusText       string            `json:"statusText"`
	Records          []recordBody      `json:"records"`
}

type clusterTextBody struct {
	Title       string   `json:"title"`
	Permissions []string `json:"permissions"`
}

// recordBody has the items of its kind only (DR-1319 to DR-1328).
type recordBody struct {
	Kind                app.RecordKind           `json:"kind"`
	RecordedAt          time.Time                `json:"recordedAt"`
	OccurredAt          time.Time                `json:"occurredAt"`
	ReplacesConsentID   string                   `json:"replacesConsentId,omitempty"`
	CDRArrangementID    string                   `json:"cdrArrangementId,omitempty"`
	ExpiresAt           *time.Time               `json:"expiresAt,omitempty"`
	ErrorCode           string                   `json:"errorCode,omitempty"`
	StartedAt           *time.Time               `json:"startedAt,omitempty"`
	Trigger             domain.CollectionTrigger `json:"trigger,omitempty"`
	Accounts            *int                     `json:"accounts,omitempty"`
	Transactions        *int                     `json:"transactions,omitempty"`
	Reason              domain.CollectionFailure `json:"reason,omitempty"`
	DataHolderBrandID   string                   `json:"dataHolderBrandId,omitempty"`
	DataHolderBrandName string                   `json:"dataHolderBrandName,omitempty"`
	Method              domain.WithdrawalMethod  `json:"method,omitempty"`
	ReplacedBy          string                   `json:"replacedBy,omitempty"`
	Ended               []app.EndedConsent       `json:"ended,omitempty"`
	NotificationKind    domain.NotificationKind  `json:"notificationKind,omitempty"`
}

type noContentRecordBody struct {
	Paragraphs []string `json:"paragraphs"`
	Record     string   `json:"record"`
	Content    string   `json:"content"`
	Reason     string   `json:"reason"`
	Link       string   `json:"link,omitempty"`
}

func noContentRecords(cdrPolicyURL string) []noContentRecordBody {
	return []noContentRecordBody{
		{
			Paragraphs: []string{
				"d",
				"da",
			},
			Record:  "CDR complaint data and CDR consumer complaints",
			Content: noContent,
			Reason:  "The brand keeps no record of complaints in the lab.",
		},
		{
			Paragraphs: []string{"f"}, Record: "Elections to delete, and withdrawals of those elections",
			Content: noContent, Reason: "The brand deletes all redundant data, so the member makes no election.",
		},
		{
			Paragraphs: []string{"m"}, Record: "Terms and conditions", Content: noContent,
			Reason: "The brand has no terms and conditions. The copy links the CDR policy.",
			Link:   cdrPolicyURL,
		},
	}
}

// statusText is the text of the status badge on the dashboard (DR-1162 to DR-1167 and DR-1254). A test compares it
// with the web app.
func statusText(status app.ConsentStatus) string {
	switch status {
	case app.StatusWaiting:
		return "Waiting for the bank"
	case app.StatusActive:
		return "Active"
	case app.StatusNeedsAttention:
		return "Needs attention"
	case app.StatusEndedByBank:
		return "Ended by the bank"
	case app.StatusExpired:
		return "Expired"
	case app.StatusWithdrawn:
		return "Withdrawn"
	case app.StatusNotConnected:
		return "Not connected"
	}

	return string(status)
}

// recordsFileName gives the file name of the example of DR-1308 also for a brand name with spaces or capitals.
func recordsFileName(brandName string, at time.Time) string {
	slug := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}

		return '-'
	}, strings.ToLower(brandName))

	return slug + "-records-" + at.UTC().Format(time.DateOnly) + ".json"
}

// copyOfRecords puts no value of the copy in telemetry, only its format and its outcome (DR-1339).
func copyOfRecords(ports Ports, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		trace.SpanFromContext(r.Context()).SetAttributes(attribute.String("app.records.format", "json"))

		memberID, ok := memberWithDetails(w, r, s, details)
		if !ok {
			return
		}

		copied, err := ports.Consents.Records(r.Context(), memberID)
		if err != nil {
			failed(r, err)
			problem.WriteUnexpected(w, r, err, "We could not get your records. Try again in a few minutes.")

			return
		}

		body := recordsBodyOf(copied, ports)

		setOutcome(r, outcomeSucceeded)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{
			"filename": recordsFileName(ports.BrandName, copied.CreatedAt),
		}))
		jsonhttp.Write(w, http.StatusOK, body)
	}
}

func recordsBodyOf(copied app.RecordsCopy, ports Ports) recordsBody {
	offered := offeredBanks(ports.Banks)
	body := recordsBody{
		FormatVersion: recordsFormatVersion, BrandName: ports.BrandName,
		AccreditationNumber: ports.Banks.AccreditationNumber(), CreatedAt: copied.CreatedAt.UTC(),
		Consents:             make([]recordsConsentBody, 0, len(copied.Consents)),
		RecordsWithNoContent: noContentRecords(ports.CDRPolicyURL),
	}

	for _, c := range copied.Consents {
		consent := recordsConsentBody{
			ConsentID: c.ConsentID, BankBrandID: c.Choices.BankBrandID, BankName: offered[c.Choices.BankBrandID].Name,
			Scopes: c.Choices.Scopes, DataClusters: []clusterTextBody{}, Use: domain.UseStatement(ports.BrandName),
			SharingDays: c.Choices.SharingDays, SharingPeriod: domain.SharingPeriodLabel(c.Choices.SharingDays),
			ConsentVersion: c.Choices.ConsentVersion, CDRArrangementID: c.CDRArrangementID, Status: c.Status,
			StatusText: statusText(c.Status), Records: make([]recordBody, 0, len(c.Records)),
		}

		for _, cluster := range c.Choices.DataClusters() {
			consent.DataClusters = append(consent.DataClusters, clusterTextBody{
				Title: cluster.Title, Permissions: cluster.Permissions,
			})
		}

		for _, rec := range c.Records {
			consent.Records = append(consent.Records, recordBodyOf(rec, offered))
		}

		body.Consents = append(body.Consents, consent)
	}

	return body
}

func recordBodyOf(r app.CopyRecord, offered map[string]app.SelectableBank) recordBody {
	return recordBody{
		Kind: r.Kind, RecordedAt: r.RecordedAt.UTC(), OccurredAt: r.OccurredAt.UTC(),
		ReplacesConsentID: r.ReplacesConsentID, CDRArrangementID: r.CDRArrangementID, ExpiresAt: utc(r.ExpiresAt),
		ErrorCode: r.ErrorCode, StartedAt: utc(r.StartedAt), Trigger: r.Trigger, Accounts: r.Accounts,
		Transactions: r.Transactions, Reason: r.Reason, DataHolderBrandID: r.DataHolderBrandID,
		DataHolderBrandName: offered[r.DataHolderBrandID].Name, Method: r.Method, ReplacedBy: r.ReplacedBy,
		Ended: r.Ended, NotificationKind: r.NotificationKind,
	}
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	return new(t.UTC())
}
