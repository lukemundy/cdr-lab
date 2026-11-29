package webapp_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type fakeWithdrawals struct {
	result    app.WithdrawalResult
	err       error
	memberID  int64
	consentID string
}

func (f *fakeWithdrawals) Withdraw(_ context.Context, memberID int64, consentID string) (app.WithdrawalResult, error) {
	f.memberID, f.consentID = memberID, consentID

	return f.result, f.err
}

func withdrawalSite(t *testing.T, withdrawals *fakeWithdrawals) (site, *http.Cookie) {
	t.Helper()

	s, cookie := consentsSite(t, &fakeConsents{})
	s.ports.Withdrawals = withdrawals

	return s, cookie
}

const withdrawalPath = "/api/consents/" + consentID + "/withdrawal"

// Verifies: DR-1182, DR-1194, DR-1195
func TestAWithdrawalOfAConsentOfTheMemberGives204(t *testing.T) {
	withdrawals := &fakeWithdrawals{result: app.WithdrawalResult{Revocation: app.RevocationAccepted}}
	s, cookie := withdrawalSite(t, withdrawals)

	r := s.do(t, http.MethodPost, withdrawalPath, "", cookie)

	require.Equal(t, http.StatusNoContent, r.rec.Code, r.rec.Body.String())
	assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
	assert.Equal(t, memberID, withdrawals.memberID)
	assert.Equal(t, consentID, withdrawals.consentID)
	assert.Equal(t, "succeeded", r.span["app.outcome"])
	assert.Equal(t, "dashboard", r.span["app.withdrawal.method"])
	assert.Equal(t, "accepted", r.span["app.revocation.outcome"])
}

// Verifies: DR-1200, DR-1195
func TestAWithdrawalWithAFailedRevocationStillGives204(t *testing.T) {
	s, cookie := withdrawalSite(t, &fakeWithdrawals{result: app.WithdrawalResult{
		Revocation: app.RevocationFailed, EndError: errors.New("revoke arrangement arr-secret: 503"),
	}})

	r := s.do(t, http.MethodPost, withdrawalPath, "", cookie)

	require.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Equal(t, "failed", r.span["app.revocation.outcome"])
	assert.Empty(t, r.span["error.type"], "the job handles the failure")

	for _, value := range r.span {
		assert.NotContains(t, value, "arr-secret", "no text of the error")
	}
}

// Verifies: DR-1192, DR-1193, DR-1194
func TestAWithdrawalOfNoCurrentConsentOfTheMemberIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		err    error
		status int
	}{
		"not of the member": {err: domain.ErrConsentNotFound, status: http.StatusNotFound},
		"ended":             {err: domain.ErrConsentEnded, status: http.StatusConflict},
		"failed":            {err: errors.New("the database is not available"), status: http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			s, cookie := withdrawalSite(t, &fakeWithdrawals{err: tc.err})

			r := s.do(t, http.MethodPost, withdrawalPath, "", cookie)

			require.Equal(t, tc.status, r.rec.Code)
			assert.Equal(t, "no-store", r.rec.Header().Get("Cache-Control"))
			assert.Contains(t, r.rec.Header().Get("Content-Type"), "application/problem+json")
			assert.NotContains(t, r.rec.Body.String(), "database")
		})
	}
}

// Verifies: DR-1156
func TestAWithdrawalNeedsASessionAndTheMemberDetails(t *testing.T) {
	s, cookie := withdrawalSite(t, &fakeWithdrawals{})
	s.ports.MemberDetails = &fakeMemberDetails{details: map[int64]domain.MemberDetails{}}

	assert.Equal(t, http.StatusForbidden, s.do(t, http.MethodPost, withdrawalPath, "").rec.Code)
	assert.Equal(t, http.StatusForbidden, s.do(t, http.MethodPost, withdrawalPath, "", cookie).rec.Code)
}

// Verifies: DR-0920, DR-1195
func TestTheCallbackOfAReplacementGivesTheRevocationOutcomeToItsSpan(t *testing.T) {
	consents := &fakeConsents{result: app.CallbackResult{
		Outcome: app.OutcomeConnected, BankBrandID: "d7385786-wattle",
		Withdrawal: app.WithdrawalResult{Revocation: app.RevocationAccepted},
	}}
	s, cookie := consentsSite(t, consents)

	r := s.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "jwt"}`, cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.Equal(t, "replacement", r.span["app.withdrawal.method"])
	assert.Equal(t, "accepted", r.span["app.revocation.outcome"])
}

// Verifies: DR-1286
func TestAReceiptThatDidNotGoChangesNoResponseAndTheSpanRecordsIt(t *testing.T) {
	mailErr := fmt.Errorf("%w: 550 no mailbox name@example.test", app.ErrMailNotSent)
	s, cookie := withdrawalSite(t, &fakeWithdrawals{result: app.WithdrawalResult{
		Revocation: app.RevocationAccepted, ReceiptError: mailErr,
	}})

	r := s.do(t, http.MethodPost, withdrawalPath, "", cookie)

	require.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Equal(t, "failed", r.span["app.receipt.outcome"])

	c, callbackCookie := consentsSite(t, &fakeConsents{result: app.CallbackResult{
		Outcome: app.OutcomeConnected, BankBrandID: "d7385786-wattle", ReceiptError: mailErr,
	}})

	r = c.do(t, http.MethodPost, "/api/authorisation-responses", `{"response": "header.claims.signature"}`,
		callbackCookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"outcome": "connected", "bankBrandId": "d7385786-wattle"}`, r.rec.Body.String())
	assert.Equal(t, "failed", r.span["app.receipt.outcome"])

	for _, value := range r.span {
		assert.NotContains(t, value, "name@example.test", "no text of the error")
	}
}
