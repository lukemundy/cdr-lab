package webapp_test

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var recordsAt = time.Date(2026, 11, 29, 9, 30, 0, 0, time.FixedZone("AWST", 8*60*60))

func recordsSite(t *testing.T, consents *fakeConsents) (site, *http.Cookie) {
	t.Helper()

	s, cookie := consentsSite(t, consents)
	s.ports.BrandName = "Sorrel"
	s.ports.CDRPolicyURL = "https://localhost:8585/cdr-policy"

	return s, cookie
}

func withdrawnCopy() app.RecordsCopy {
	given := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)

	return app.RecordsCopy{CreatedAt: recordsAt, Consents: []app.CopyConsent{
		{
			ConsentID: "c-2", Status: app.StatusNotConnected,
			Choices: domain.ConsentChoices{
				BankBrandID: "removed-bank", Scopes: []string{domain.ScopeAccountsBasic}, SharingDays: 30,
				ConsentVersion: 1,
			},
			Records: []app.CopyRecord{
				{Kind: app.RecordConsentGiven, RecordedAt: given.Add(time.Hour), OccurredAt: given.Add(time.Hour)},
				{
					Kind: app.RecordAuthorisationNotGranted, RecordedAt: given.Add(2 * time.Hour),
					OccurredAt: given.Add(90 * time.Minute), ErrorCode: "access_denied",
				},
			},
		},
		{
			ConsentID: "c-1", Status: app.StatusWithdrawn, CDRArrangementID: "arrangement-1",
			Choices: domain.ConsentChoices{
				BankBrandID: "d7385786-wattle", Scopes: []string{domain.ScopeAccountsBasic, domain.ScopeTransactions},
				SharingDays: 90, ConsentVersion: 3,
			},
			Records: []app.CopyRecord{
				{Kind: app.RecordConsentGiven, RecordedAt: given, OccurredAt: given},
				{
					Kind: app.RecordAuthorisationGranted, RecordedAt: given.Add(time.Minute),
					OccurredAt: given.Add(time.Minute), CDRArrangementID: "arrangement-1",
					ExpiresAt: new(given.Add(90 * 24 * time.Hour)),
				},
				{
					Kind: app.RecordCollectionSucceeded, RecordedAt: given.Add(3 * time.Minute),
					OccurredAt: given.Add(2 * time.Minute), StartedAt: new(given.Add(time.Minute)),
					Trigger: domain.TriggerFirst, Accounts: new(2), Transactions: new(0),
				},
				{
					Kind: app.RecordCollectionFailed, RecordedAt: given.Add(24 * time.Hour),
					OccurredAt: given.Add(24 * time.Hour), StartedAt: new(given.Add(24 * time.Hour)),
					Trigger: domain.TriggerScheduled, Reason: domain.BankUnavailable,
				},
				{
					Kind: app.RecordNoticeFromBank, RecordedAt: given.Add(36 * time.Hour),
					OccurredAt: given.Add(36 * time.Hour), DataHolderBrandID: "d7385786-wattle",
				},
				{
					Kind: app.RecordConsentWithdrawn, RecordedAt: given.Add(48 * time.Hour),
					OccurredAt: given.Add(48 * time.Hour), Method: domain.WithdrawnOnDashboard,
					Ended: []app.EndedConsent{app.UseConsent},
				},
				{
					Kind: app.RecordNotificationSent, RecordedAt: given.Add(48 * time.Hour),
					OccurredAt: given.Add(48 * time.Hour), NotificationKind: domain.ReceiptOfWithdrawal,
				},
				{
					Kind: app.RecordDataDeleted, RecordedAt: given.Add(49 * time.Hour),
					OccurredAt: given.Add(49 * time.Hour),
				},
			},
		},
	}}
}

// Verifies: DR-1305, DR-1307, DR-1308, DR-1309, DR-1310, DR-1313, DR-1314, DR-1315, DR-1317, DR-1318, DR-1319
// Verifies: DR-1320, DR-1321, DR-1322, DR-1323, DR-1324, DR-1325, DR-1327, DR-1328, DR-1329, DR-1330, DR-1331, DR-1337
func TestTheCopyOfTheRecordsIsAJSONFileWithEachConsentAndEachRecordOfItsStream(t *testing.T) {
	consents := &fakeConsents{records: withdrawnCopy()}
	s, cookie := recordsSite(t, consents)

	r := s.do(t, http.MethodGet, "/api/records", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code, r.rec.Body.String())
	assert.Equal(t, memberID, consents.memberID)
	assert.Equal(t, "application/json", r.rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
	assert.Equal(t, `attachment; filename=sorrel-records-2026-11-29.json`, r.rec.Header().Get("Content-Disposition"))

	accounts := `{"title": "Account name, type and balance",
		"permissions": ["Name of account", "Type of account", "Account balance"]}`
	use := `"We use your data only to show your accounts, balances and transactions to you in Sorrel. ` +
		`We do not use it for any other purpose."`
	assert.JSONEq(t, `{
		"formatVersion": 1, "brandName": "Sorrel", "accreditationNumber": "ADR-SRL-0001",
		"createdAt": "2026-11-29T01:30:00Z",
		"consents": [
			{"consentId": "c-2", "bankBrandId": "removed-bank", "scopes": ["bank:accounts.basic:read"],
				"dataClusters": [`+accounts+`], "use": `+use+`, "sharingDays": 30,
				"sharingPeriod": "1 month (30 days)", "consentVersion": 1, "status": "not_connected",
				"statusText": "Not connected", "records": [
					{"kind": "consent_given", "recordedAt": "2026-11-20T09:00:00Z",
						"occurredAt": "2026-11-20T09:00:00Z"},
					{"kind": "authorisation_not_granted", "recordedAt": "2026-11-20T10:00:00Z",
						"occurredAt": "2026-11-20T09:30:00Z", "errorCode": "access_denied"}
				]},
			{"consentId": "c-1", "bankBrandId": "d7385786-wattle", "bankName": "Wattle Bank",
				"scopes": ["bank:accounts.basic:read", "bank:transactions:read"],
				"dataClusters": [`+accounts+`, {"title": "Transaction details", "permissions": [
					"Incoming and outgoing transactions", "Amounts", "Dates", "Descriptions of transactions",
					"Who you have sent money to and received money from"]}],
				"use": `+use+`, "sharingDays": 90, "sharingPeriod": "3 months (90 days)", "consentVersion": 3,
				"cdrArrangementId": "arrangement-1", "status": "withdrawn", "statusText": "Withdrawn", "records": [
					{"kind": "consent_given", "recordedAt": "2026-11-20T08:00:00Z",
						"occurredAt": "2026-11-20T08:00:00Z"},
					{"kind": "authorisation_granted", "recordedAt": "2026-11-20T08:01:00Z",
						"occurredAt": "2026-11-20T08:01:00Z", "cdrArrangementId": "arrangement-1",
						"expiresAt": "2027-02-18T08:00:00Z"},
					{"kind": "collection_succeeded", "recordedAt": "2026-11-20T08:03:00Z",
						"occurredAt": "2026-11-20T08:02:00Z", "startedAt": "2026-11-20T08:01:00Z",
						"trigger": "first", "accounts": 2, "transactions": 0},
					{"kind": "collection_failed", "recordedAt": "2026-11-21T08:00:00Z",
						"occurredAt": "2026-11-21T08:00:00Z", "startedAt": "2026-11-21T08:00:00Z",
						"trigger": "scheduled", "reason": "bank_unavailable"},
					{"kind": "notice_from_bank", "recordedAt": "2026-11-21T20:00:00Z",
						"occurredAt": "2026-11-21T20:00:00Z", "dataHolderBrandId": "d7385786-wattle",
						"dataHolderBrandName": "Wattle Bank"},
					{"kind": "consent_withdrawn", "recordedAt": "2026-11-22T08:00:00Z",
						"occurredAt": "2026-11-22T08:00:00Z", "method": "dashboard", "ended": ["use"]},
					{"kind": "notification_sent", "recordedAt": "2026-11-22T08:00:00Z",
						"occurredAt": "2026-11-22T08:00:00Z", "notificationKind": "receipt_withdrawal"},
					{"kind": "data_deleted", "recordedAt": "2026-11-22T09:00:00Z",
						"occurredAt": "2026-11-22T09:00:00Z"}
				]}
		],
		"recordsWithNoContent": [
			{"paragraphs": ["d", "da"], "record": "CDR complaint data and CDR consumer complaints",
				"content": "None", "reason": "The brand keeps no record of complaints in the lab."},
			{"paragraphs": ["f"], "record": "Elections to delete, and withdrawals of those elections",
				"content": "None",
				"reason": "The brand deletes all redundant data, so the member makes no election."},
			{"paragraphs": ["m"], "record": "Terms and conditions", "content": "None",
				"reason": "The brand has no terms and conditions. The copy links the CDR policy.",
				"link": "https://localhost:8585/cdr-policy"}
		]
	}`, r.rec.Body.String())
}

// Verifies: DR-1339
func TestTheSpanOfACopyHasItsFormatAndItsOutcomeOnly(t *testing.T) {
	s, cookie := recordsSite(t, &fakeConsents{records: withdrawnCopy()})

	r := s.do(t, http.MethodGet, "/api/records", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.Equal(t, "json", r.span["app.records.format"])
	assert.Equal(t, "succeeded", r.span["app.outcome"])

	for key, value := range r.span {
		assert.NotContains(t, value, "arrangement-1", key)
		assert.NotContains(t, value, "c-1", key)
	}
}

func TestAFailureToReadTheRecordsIsAnUnexpectedError(t *testing.T) {
	s, cookie := recordsSite(t, &fakeConsents{err: errors.New("down")})

	r := s.do(t, http.MethodGet, "/api/records", "", cookie)

	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
	assert.Empty(t, r.rec.Header().Get("Content-Disposition"))
	assert.Equal(t, "failed", r.span["app.outcome"])
}

// The copy gives the text of the status badge of the dashboard (DR-1315), so the Go text is the same as the text of
// the web app.
//
// Verifies: DR-1315
func TestTheStatusTextOfTheCopyIsTheTextOfTheStatusBadge(t *testing.T) {
	source, err := os.ReadFile(filepath.Clean("../../../../../web/apps/datarecipient-app/src/DataSharingPage.tsx"))
	require.NoError(t, err)

	labels := regexp.MustCompile(`(\w+): \{ label: "([^"]+)"`).FindAllStringSubmatch(string(source), -1)
	require.Len(t, labels, 7)

	for _, label := range labels {
		consents := &fakeConsents{records: app.RecordsCopy{CreatedAt: recordsAt, Consents: []app.CopyConsent{{
			ConsentID: "c-1", Status: app.ConsentStatus(label[1]), Records: []app.CopyRecord{},
			Choices: domain.ConsentChoices{Scopes: []string{domain.ScopeAccountsBasic}, SharingDays: 30},
		}}}}
		s, cookie := recordsSite(t, consents)

		r := s.do(t, http.MethodGet, "/api/records", "", cookie)

		require.Equal(t, http.StatusOK, r.rec.Code, label[1])
		assert.Contains(t, r.rec.Body.String(), `"statusText":"`+label[2]+`"`, label[1])
	}
}
