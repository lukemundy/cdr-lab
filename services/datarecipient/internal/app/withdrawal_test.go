package app_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const newConsentID = "1a2b3c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d"

// revoker is the CDR client library for the revocation. It gives err for each revocation.
type revoker struct {
	err         error
	revocations []cdrclient.Revocation
}

func (r *revoker) RevokeArrangement(_ context.Context, revocation cdrclient.Revocation) error {
	r.revocations = append(r.revocations, revocation)

	return r.err
}

var revocationOfConsent = []cdrclient.Revocation{{
	Issuer: bankIssuer, ClientID: bankClient, CDRArrangementID: "arrangement-1",
}}

// attention makes the connection of consentID need attention.
func attention(t *testing.T, c *consentsTest) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.RecordCollectionFailure{
		StartedAt: startTime, EndedAt: startTime, Trigger: domain.TriggerScheduled, Reason: domain.ArrangementEnded,
	}))
}

func newWithdrawalEnds(c *consentsTest, ends *memoryEnds, cdr *revoker) app.ConsentEnds {
	e := newEnds(c, ends)
	e.Banks, e.Registrations, e.CDR = banksOf{consentBank}, fakeRegistration{}, cdr

	return e
}

func lastEvents(t *testing.T, c *consentsTest, n int) []domain.ConsentEvent {
	t.Helper()

	events := c.events.events(t)

	return events[len(events)-n:]
}

func countOf[E domain.ConsentEvent](t *testing.T, c *consentsTest) int {
	t.Helper()

	var n int

	for _, e := range c.events.events(t) {
		if _, ok := e.(E); ok {
			n++
		}
	}

	return n
}

// Verifies: DR-1182, DR-1196, DR-1198, DR-1199, DR-0830, DR-0831, CDRC-0089
func TestAWithdrawalRevokesTheArrangementAndThenDeletesTheData(t *testing.T) {
	for name, revokeErr := range map[string]error{
		"204": nil,
		"422": fmt.Errorf("%w: 422", cdrclient.ErrArrangementNotValid),
	} {
		t.Run(name, func(t *testing.T) {
			c := connected(t)
			c.now = startTime.Add(time.Hour)
			ends := &memoryEnds{deleteOK: true}
			cdr := &revoker{err: revokeErr}

			result, err := newWithdrawalEnds(c, ends, cdr).Withdraw(t.Context(), member, consentID)

			require.NoError(t, err)
			assert.Equal(t, app.WithdrawalResult{Revocation: app.RevocationAccepted}, result)
			assert.Equal(t, revocationOfConsent, cdr.revocations)
			assert.Equal(t, []string{consentID}, ends.deleted)
			assert.Equal(t, []domain.ConsentEvent{
				domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: c.now},
				domain.ConsentDataDeleted{},
			}, lastEvents(t, c, 2))
		})
	}
}

// Verifies: DR-1192, DR-1193
func TestAWithdrawalNeedsACurrentConsentOfTheMember(t *testing.T) {
	c := connected(t)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}
	e := newWithdrawalEnds(c, ends, cdr)

	_, err := e.Withdraw(t.Context(), 7, consentID)
	require.ErrorIs(t, err, domain.ErrConsentNotFound, "a consent of a different member")

	_, err = e.Withdraw(t.Context(), member, newConsentID)
	require.ErrorIs(t, err, domain.ErrConsentNotFound, "no consent")

	_, err = e.Withdraw(t.Context(), member, consentID)
	require.NoError(t, err)

	_, err = e.Withdraw(t.Context(), member, consentID)
	require.ErrorIs(t, err, domain.ErrConsentEnded, "a second withdrawal")
	assert.Len(t, cdr.revocations, 1)
}

// Verifies: DR-1200, DR-0922
func TestAWithdrawalWithAFailedRevocationCompletesAndKeepsTheData(t *testing.T) {
	c := connected(t)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{err: &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}}

	result, err := newWithdrawalEnds(c, ends, cdr).Withdraw(t.Context(), member, consentID)

	require.NoError(t, err, "the withdrawal completes for the member")
	assert.Equal(t, app.RevocationFailed, result.Revocation)
	require.Error(t, result.EndError)
	assert.Empty(t, ends.deleted, "the data stays for the next attempt")
	assert.IsType(t, domain.ConsentWithdrawn{}, lastEvents(t, c, 1)[0])
}

// Verifies: DR-1201
func TestAWithdrawalBeforeTheAuthorisationCallsNoBankAndRefusesTheCallback(t *testing.T) {
	c := newConsentsTest()
	c.start(t)

	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}

	result, err := newWithdrawalEnds(c, ends, cdr).Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	assert.Equal(t, app.WithdrawalResult{}, result)
	assert.Empty(t, cdr.revocations)
	assert.Empty(t, ends.deleted)
	assert.Contains(t, c.flows.ended, consentID, "the flow ends")

	_, err = c.consents.Complete(t.Context(), session, response(t, flowState))
	require.ErrorIs(t, err, app.ErrInvalidCallback)
	assert.Empty(t, c.bank.exchanges)
}

// Verifies: DR-1184
func TestAWithdrawalOfAConsentWhoseCallbackIsInProgressIsRefused(t *testing.T) {
	c := newConsentsTest()
	c.start(t)
	_, err := c.flows.EndFlow(t.Context(), consentID, startTime)
	require.NoError(t, err)

	_, err = newWithdrawalEnds(c, &memoryEnds{}, &revoker{}).Withdraw(t.Context(), member, consentID)

	require.ErrorIs(t, err, domain.ErrConsentEnded)
	assert.Len(t, c.events.events(t), 1, "no withdrawal")
}

// Verifies: DR-0919, DR-0921
func TestANewConsentReplacesOnlyAConnectionOfTheMemberAtTheBankThatNeedsAttention(t *testing.T) {
	replaces := form()
	replaces.ReplacesConsentID = consentID

	c := connected(t)
	_, err := c.consents.Give(t.Context(), member, customer, replaces)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a connection that does not need attention")

	attention(t, c)

	other := replaces
	other.BankBrandID = "redgum"
	c.consents.Banks = banksOf{consentBank, {BrandID: "redgum", Name: "Redgum Bank"}}
	_, err = c.consents.Give(t.Context(), member, customer, other)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a different bank")

	_, err = c.consents.Give(t.Context(), 7, customer, replaces)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "a different member")

	unknown := replaces
	unknown.ReplacesConsentID = "9d8c7b6a-5f4e-4d3c-8b2a-1f0e9d8c7b6a"
	_, err = c.consents.Give(t.Context(), member, customer, unknown)
	require.ErrorIs(t, err, app.ErrNotReplaceable, "no consent")

	c.consents.NewID = func() string { return newConsentID }
	id, err := c.consents.Give(t.Context(), member, customer, replaces)
	require.NoError(t, err)

	state, _, err := app.ConsentType.Load(t.Context(), c.events, id)
	require.NoError(t, err)
	assert.Equal(t, consentID, state.Replaces)
}

// Verifies: DR-0920, DR-1196, DR-1198, DR-1199
func TestTheCallbackOfAReplacementWithdrawsTheOldConsentAndRevokesItsArrangement(t *testing.T) {
	c := connected(t)
	attention(t, c)

	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}
	c.consents.Withdrawals = newWithdrawalEnds(c, ends, cdr)

	replaces := form()
	replaces.ReplacesConsentID = consentID
	c.consents.NewID = func() string { return newConsentID }
	_, err := c.consents.Give(t.Context(), member, customer, replaces)
	require.NoError(t, err)
	_, err = c.consents.Start(t.Context(), session, newConsentID)
	require.NoError(t, err)

	c.now = startTime.Add(10 * time.Minute)
	result, err := c.consents.Complete(t.Context(), session, response(t, flowState))

	require.NoError(t, err)
	assert.Equal(t, app.OutcomeConnected, result.Outcome)
	assert.Equal(t, app.WithdrawalResult{Revocation: app.RevocationAccepted}, result.Withdrawal)
	assert.Equal(t, revocationOfConsent, cdr.revocations)
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.Equal(t, []domain.ConsentEvent{
		domain.ConsentWithdrawn{
			Method: domain.WithdrawnByReplacement, ReplacedBy: newConsentID, WithdrawnAt: c.now,
		},
		domain.ConsentDataDeleted{},
	}, lastEvents(t, c, 2))
}

func withdrawal(at time.Time) app.Withdrawal {
	return app.Withdrawal{ConsentID: consentID, WithdrawnAt: at, ReplacedBy: newConsentID}
}

// Verifies: DR-0920, DR-0830, DR-0831
func TestTheJobRecordsAReplacementThatTheCallbackDidNotRecord(t *testing.T) {
	c := connected(t)
	attention(t, c)

	replacedAt := startTime.Add(time.Hour)
	c.now = replacedAt.Add(5 * time.Minute)
	ends := &memoryEnds{withdrawals: []app.Withdrawal{withdrawal(replacedAt)}, deleteOK: true}
	cdr := &revoker{}

	count, err := newWithdrawalEnds(c, ends, cdr).EndWithdrawals(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, revocationOfConsent, cdr.revocations)
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.Equal(t, []domain.ConsentEvent{
		domain.ConsentWithdrawn{
			Method:      domain.WithdrawnByReplacement,
			ReplacedBy:  newConsentID,
			WithdrawnAt: replacedAt,
		},
		domain.ConsentDataDeleted{},
	}, lastEvents(t, c, 2))
}

// Verifies: DR-0922
func TestAFailedRevocationKeepsTheDataAndIsTriedAgainFor1Hour(t *testing.T) {
	c := connected(t)
	cdr := &revoker{err: &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}}
	ends := &memoryEnds{deleteOK: true}

	withdrawnAt := startTime.Add(time.Hour)
	c.now = withdrawnAt
	_, err := newWithdrawalEnds(c, ends, cdr).Withdraw(t.Context(), member, consentID)
	require.NoError(t, err)

	ends.withdrawals = []app.Withdrawal{{ConsentID: consentID, WithdrawnAt: withdrawnAt}}

	c.now = withdrawnAt.Add(5 * time.Minute)
	_, err = newWithdrawalEnds(c, ends, cdr).EndWithdrawals(t.Context())
	require.Error(t, err)
	assert.Len(t, cdr.revocations, 2)
	assert.Empty(t, ends.deleted, "the data stays for the next attempt")

	c.now = withdrawnAt.Add(app.RevocationRetry)
	_, err = newWithdrawalEnds(c, ends, cdr).EndWithdrawals(t.Context())

	require.Error(t, err, "the deletion with no revocation is an error to see in the logs")
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.Equal(t, 1, countOf[domain.ConsentWithdrawn](t, c), "one record of the withdrawal")
	assert.Equal(t, 1, countOf[domain.ConsentDataDeleted](t, c))
}

// Verifies: DR-0922
func TestAFailedRevocationThatTheJobTriesAgainDeletesTheDataWhenTheBankAccepts(t *testing.T) {
	c := connected(t)
	cdr := &revoker{err: &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}}
	ends := &memoryEnds{deleteOK: true}

	_, err := newWithdrawalEnds(c, ends, cdr).Withdraw(t.Context(), member, consentID)
	require.NoError(t, err)

	cdr.err = nil
	ends.withdrawals = []app.Withdrawal{{ConsentID: consentID, WithdrawnAt: startTime}}
	c.now = startTime.Add(5 * time.Minute)
	_, err = newWithdrawalEnds(c, ends, cdr).EndWithdrawals(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentDataDeleted{}}, lastEvents(t, c, 1))
}

func TestAReplacementThatCannotBeRecordedRevokesNothing(t *testing.T) {
	c := newConsentsTest()
	c.give(t)
	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.RefuseAuthorisation{
		ErrorCode: "access_denied",
	}))

	ends := &memoryEnds{withdrawals: []app.Withdrawal{withdrawal(startTime)}, deleteOK: true}
	cdr := &revoker{}

	_, err := newWithdrawalEnds(c, ends, cdr).EndWithdrawals(t.Context())

	require.ErrorIs(t, err, domain.ErrConsentEnded)
	assert.Empty(t, cdr.revocations)
	assert.Empty(t, ends.deleted)
}
