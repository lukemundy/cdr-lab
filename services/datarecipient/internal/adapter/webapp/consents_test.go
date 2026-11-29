package webapp_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	consentID       = "0f7d3c1e-5b2a-4c8d-9e6f-1a2b3c4d5e6f"
	authorisationAt = "https://localhost:8181/authorize?client_id=c&request_uri=urn:1"
)

type fakeConsents struct {
	err         error
	form        domain.ConsentForm
	memberID    int64
	customer    cdrclient.CustomerPresent
	session     app.Session
	response    string
	result      app.CallbackResult
	connections []app.Connection
	run         app.MemberRun
	runConsent  string
}

func (f *fakeConsents) Give(
	_ context.Context,
	memberID int64,
	customer cdrclient.CustomerPresent,
	form domain.ConsentForm,
) (string, error) {
	f.memberID, f.customer, f.form = memberID, customer, form

	return consentID, f.err
}

func (f *fakeConsents) Start(_ context.Context, session app.Session, id string) (string, error) {
	f.session = session

	if id != consentID {
		return "", domain.ErrConsentNotFound
	}

	return authorisationAt, f.err
}

func (f *fakeConsents) Complete(_ context.Context, session app.Session, response string) (app.CallbackResult, error) {
	f.session, f.response = session, response

	return f.result, f.err
}

func (f *fakeConsents) RequestRun(
	_ context.Context, memberID int64, consentID string, customer cdrclient.CustomerPresent,
) (app.MemberRun, error) {
	f.memberID, f.runConsent, f.customer = memberID, consentID, customer

	return f.run, f.err
}

func (f *fakeConsents) ConnectionsOf(_ context.Context, memberID int64) ([]app.Connection, error) {
	f.memberID = memberID

	return f.connections, f.err
}

func consentsSite(t *testing.T, consents *fakeConsents) (site, *http.Cookie) {
	t.Helper()

	s, cookie := banksSite(t, withDetails())
	s.ports.Consents = consents

	return s, cookie
}

const consentRequest = `{"bankBrandId": "d7385786-wattle", "transactions": true, "sharingPeriodDays": 90,
	"consentVersion": 1}`

// Verifies: DR-0823, DR-0833, DR-1006
func TestAConsentHasTheChoicesOfTheMemberAndTheClientIPAndHeaders(t *testing.T) {
	consents := &fakeConsents{}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodPost, "/api/consents", consentRequest, cookie)

	require.Equal(t, http.StatusCreated, r.rec.Code, r.rec.Body.String())
	assert.JSONEq(t, `{"consentId": "`+consentID+`"}`, r.rec.Body.String())
	assert.Equal(t, domain.ConsentForm{
		BankBrandID: "d7385786-wattle", Transactions: true, SharingPeriodDays: 90, ConsentVersion: 1,
	}, consents.form)
	assert.Equal(t, memberID, consents.memberID)
	assert.NotEmpty(t, consents.customer.IPAddress)
	assert.Equal(t, browserAgent, consents.customer.UserAgent)
	assert.Equal(t, "en-AU", consents.customer.AcceptLanguage)
}

// Verifies: DR-0822
func TestAConsentWithNoSharingPeriodGetsAFieldError(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: domain.ValidationError{Errors: []domain.FieldError{
		{Field: "sharingPeriodDays", Detail: "Select how long you want to share your data"},
	}}})

	r := s.do(t, http.MethodPost, "/api/consents", consentRequest, cookie)

	require.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), `"pointer":"#/sharingPeriodDays"`)
}

// Verifies: DR-0803, DR-0411
func TestTheOperationsThatConnectABankNeedASessionAndTheMemberDetails(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{})
	s.ports.MemberDetails = &fakeMemberDetails{details: map[int64]domain.MemberDetails{}}

	for _, op := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/consents", consentRequest},
		{http.MethodPost, "/api/consents/" + consentID + "/authorisation", ""},
		{http.MethodGet, "/api/connections", ""},
		{http.MethodPost, "/api/connections/" + consentID + "/collection-runs", ""},
	} {
		assert.Equal(t, http.StatusForbidden, s.do(t, op.method, op.path, op.body).rec.Code, "no session: "+op.path)
		assert.Equal(t, http.StatusForbidden, s.do(t, op.method, op.path, op.body, cookie).rec.Code,
			"no details: "+op.path)
	}

	assert.Equal(t, http.StatusForbidden,
		s.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "jwt"}`).rec.Code)
}

// Verifies: DR-0900, DR-0904
func TestTheStartGivesTheURLOfTheAuthorisationEndpointAndBindsTheFlowToTheSession(t *testing.T) {
	consents := &fakeConsents{}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodPost, "/api/consents/"+consentID+"/authorisation", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"authorisationUrl": "`+authorisationAt+`"}`, r.rec.Body.String())
	assert.Equal(t, app.Session{MemberID: memberID, ID: cookie.Value}, consents.session)

	r = s.do(t, http.MethodPost, "/api/consents/other/authorisation", "", cookie)
	assert.Equal(t, http.StatusNotFound, r.rec.Code)
}

// Verifies: DR-0729, DR-0905
func TestAStartThatTheBankRefusesSaysThatTheBankCannotBeConnectedNow(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: app.ErrBankNotAvailable})

	r := s.do(t, http.MethodPost, "/api/consents/"+consentID+"/authorisation", "", cookie)

	require.Equal(t, http.StatusServiceUnavailable, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), "We cannot connect this bank now")
}

// Verifies: DR-0906, DR-0907, DR-0917
func TestTheCallbackGivesTheOutcomeOfTheFlowOfTheSession(t *testing.T) {
	consents := &fakeConsents{result: app.CallbackResult{Outcome: app.OutcomeConnected, BankBrandID: "d7385786-wattle"}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "header.claims.signature"}`, cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"outcome": "connected", "bankBrandId": "d7385786-wattle"}`, r.rec.Body.String())
	assert.Equal(t, "header.claims.signature", consents.response)
	assert.Equal(t, app.Session{MemberID: memberID, ID: cookie.Value}, consents.session)
}

// Verifies: DR-0908, DR-0909
func TestACallbackThatCompletesNoFlowGets400(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: app.ErrInvalidCallback})

	r := s.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "jwt"}`, cookie)

	require.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(), "This link does not work")
}

func TestAFailureOfTheCallbackIsAnUnexpectedError(t *testing.T) {
	s, cookie := consentsSite(t, &fakeConsents{err: errors.New("the database is not available")})

	r := s.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "jwt"}`, cookie)

	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
	assert.NotContains(t, r.rec.Body.String(), "database")
}

// Verifies: DR-1004, DR-1005, DR-1006, DR-1008, DR-1021
func TestAMemberStartsARunOfAConnectionOrGetsTheReasonForNoRun(t *testing.T) {
	available := time.Date(2026, 11, 29, 8, 15, 0, 0, time.UTC)

	for name, tc := range map[string]struct {
		run    app.MemberRun
		err    error
		status int
		body   string
	}{
		"started":     {run: app.MemberRun{Started: true}, status: http.StatusAccepted, body: `{"started": true}`},
		"in progress": {status: http.StatusOK, body: `{"started": false}`},
		"too soon": {
			run: app.MemberRun{AvailableAt: available}, status: http.StatusOK,
			body: `{"started": false, "availableAt": "2026-11-29T08:15:00Z"}`,
		},
		"not a connection": {err: domain.ErrConsentNotFound, status: http.StatusNotFound},
		"needs attention":  {err: app.ErrNeedsAttention, status: http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			consents := &fakeConsents{run: tc.run, err: tc.err}
			s, cookie := consentsSite(t, consents)

			r := s.do(t, http.MethodPost, "/api/connections/c-1/collection-runs", "", cookie)

			require.Equal(t, tc.status, r.rec.Code, r.rec.Body.String())

			if tc.body != "" {
				assert.JSONEq(t, tc.body, r.rec.Body.String())
			}

			assert.Equal(t, memberID, consents.memberID)
			assert.Equal(t, "c-1", consents.runConsent)
			assert.Equal(t, browserAgent, consents.customer.UserAgent)
			assert.NotEmpty(t, consents.customer.IPAddress)
		})
	}
}

// Verifies: DR-1101, DR-0722, DR-1102
func TestTheConnectionsHaveTheNameAndTheLogoOfEachBankAndTheLastCollection(t *testing.T) {
	connected := time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
	collected := connected.Add(3 * time.Second)
	consents := &fakeConsents{connections: []app.Connection{
		{ConsentID: "c-2", BankBrandID: "removed-bank", AuthorisedAt: connected.Add(time.Hour), Collecting: true},
		{
			ConsentID: "c-1", BankBrandID: "d7385786-wattle", AuthorisedAt: connected, LastCollectedAt: &collected,
			NeedsAttention: true, LastRunFailed: true,
		},
	}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodGet, "/api/connections", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"connections": [
		{"consentId": "c-2", "bankBrandId": "removed-bank", "brandName": "Your bank",
			"connectedAt": "2026-11-29T09:00:00Z", "collecting": true, "needsAttention": false,
			"lastRunFailed": false},
		{"consentId": "c-1", "bankBrandId": "d7385786-wattle", "brandName": "Wattle Bank",
			"logoPath": "/bank-logos/d7385786-wattle", "connectedAt": "2026-11-29T08:00:00Z",
			"lastCollectedAt": "2026-11-29T08:00:03Z", "collecting": false, "needsAttention": true,
			"lastRunFailed": true}
	]}`, r.rec.Body.String())
	assert.Equal(t, memberID, consents.memberID)
}
