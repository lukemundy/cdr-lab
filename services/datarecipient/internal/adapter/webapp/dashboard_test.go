package webapp_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// Verifies: DR-1157, DR-1161, DR-1168, DR-1170, DR-1171, DR-1173, DR-1175, DR-1192, DR-1194, DR-1255
func TestTheConsentsHaveTheirBankTheirStatusTheirDetailsAndEachDataClusterWithItsCollections(t *testing.T) {
	given := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	authorised, expires := given.Add(time.Minute), given.Add(90*24*time.Hour)
	firstRun, lastRun := given.Add(2*time.Minute), given.Add(24*time.Hour)
	ended, deleted := given.Add(48*time.Hour), given.Add(48*time.Hour+time.Minute)
	notice := given.Add(36 * time.Hour)
	consents := &fakeConsents{summaries: []app.ConsentSummary{
		{
			ConsentID: "c-2", BankBrandID: "removed-bank", GivenAt: given.Add(time.Hour), SharingDays: 30,
			ConsentVersion: 1,
			Status:         app.StatusWaiting,
		},
		{
			ConsentID: "c-1", BankBrandID: "d7385786-wattle", GivenAt: given, SharingDays: 90, ConsentVersion: 1,
			TransactionsShared: true, AuthorisedAt: &authorised, ExpiresAt: &expires, WithdrawnAt: &ended,
			DataDeletedAt: &deleted, CollectionEndedAt: &notice, FirstCollectedAt: &firstRun, LastCollectedAt: &lastRun,
			Collections: 2, Status: app.StatusWithdrawn, EndedAt: &ended,
		},
	}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodGet, "/api/consents", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code, r.rec.Body.String())
	assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
	assert.JSONEq(t, `{"consents": [
		{"consentId": "c-2", "bankBrandId": "removed-bank", "brandName": "Your bank", "status": "waiting",
			"givenAt": "2026-11-29T09:00:00Z", "sharingDays": 30, "consentVersion": 1, "dataClusters": [
				{"scope": "bank:accounts.basic:read", "collections": 0}
			]},
		{"consentId": "c-1", "bankBrandId": "d7385786-wattle", "brandName": "Wattle Bank",
			"logoPath": "/bank-logos/d7385786-wattle", "status": "withdrawn", "givenAt": "2026-11-29T08:00:00Z",
			"sharingDays": 90, "consentVersion": 1, "expiresAt": "2027-02-27T08:00:00Z",
			"endedAt": "2026-12-01T08:00:00Z", "collectionEndedAt": "2026-11-30T20:00:00Z",
			"dataDeletedAt": "2026-12-01T08:01:00Z", "dataClusters": [
				{"scope": "bank:accounts.basic:read", "firstCollectedAt": "2026-11-29T08:02:00Z",
					"lastCollectedAt": "2026-11-30T08:00:00Z", "collections": 2},
				{"scope": "bank:transactions:read", "firstCollectedAt": "2026-11-29T08:02:00Z",
					"lastCollectedAt": "2026-11-30T08:00:00Z", "collections": 2}
			]}
	]}`, r.rec.Body.String())
	assert.Equal(t, memberID, consents.memberID)
}

// Verifies: DR-1159
func TestAMemberWithNoConsentGetsAnEmptyList(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{})

	r := s.do(t, http.MethodGet, "/api/consents", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"consents": []}`, r.rec.Body.String())
}

func TestAFailureToReadTheConsentsIsAnUnexpectedError(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: errors.New("down")})

	r := s.do(t, http.MethodGet, "/api/consents", "", cookie)

	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
}

// Verifies: DR-1278
func TestADashboardUseThatIsNotRecordedKeepsThePageAndTheSpanRecordsIt(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{
		summaries: []app.ConsentSummary{{ConsentID: "c-1", BankBrandID: "d7385786-wattle", Status: app.StatusWaiting}},
		useErr:    errors.New("down: member@example.test"),
	})

	r := s.do(t, http.MethodGet, "/api/consents", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"consentId":"c-1"`)
	assert.Equal(t, "failed", r.span["app.dashboard_use.outcome"])

	for _, value := range r.span {
		assert.NotContains(t, value, "member@example.test", "no text of the error")
	}
}
