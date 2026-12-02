package app_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const resourceBaseURI = "https://wattle-bank:8083"

var (
	collectionBank = domain.Bank{
		BrandID: "wattle", Name: "Wattle Bank", Issuer: bankIssuer, ResourceBaseURI: resourceBaseURI,
	}
	lastSignIn = startTime.Add(-time.Hour)
	// consentExpiresAt is the end of the sharing period of the consent of newCollectionsTest.
	consentExpiresAt = startTime.Add(90 * 24 * time.Hour)
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func (c *clock) Wait(ctx context.Context, d time.Duration) error {
	c.now = c.now.Add(d)

	return ctx.Err()
}

type dataKey struct{}

// collectingEvents keeps the collected data of an append that has it, as the event store does in the transaction.
type collectingEvents struct {
	*memoryEvents

	collected map[string]domain.CollectedData
	// beforeAppend runs one time before the next append, as an append of a different request does.
	beforeAppend func()
}

func (s *collectingEvents) Append(ctx context.Context, appends ...eventsourcing.Append) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if before := s.beforeAppend; before != nil {
		s.beforeAppend = nil

		before()
	}

	if err := s.memoryEvents.Append(ctx, appends...); err != nil {
		return err
	}

	if data, ok := ctx.Value(dataKey{}).(domain.CollectedData); ok {
		s.collected[appends[0].StreamID] = data
	}

	return nil
}

type replacements struct{}

func (replacements) WithReplacement(ctx context.Context, _ string, data domain.CollectedData) context.Context {
	return context.WithValue(ctx, dataKey{}, data)
}

func (m memoryTokens) Tokens(_ context.Context, id string) (app.ConnectionTokens, error) {
	tokens, ok := m[id]
	if !ok {
		return app.ConnectionTokens{}, errors.New("no tokens")
	}

	return tokens, nil
}

func (m memoryTokens) UpdateAccessToken(_ context.Context, id string, tokens app.ConnectionTokens) error {
	m[id] = tokens

	return nil
}

type refresher struct {
	refreshes []cdrclient.Refresh
	err       error
	clock     *clock
}

func (r *refresher) RefreshTokens(_ context.Context, refresh cdrclient.Refresh) (cdrclient.Tokens, error) {
	r.refreshes = append(r.refreshes, refresh)
	if r.err != nil {
		return cdrclient.Tokens{}, r.err
	}

	return cdrclient.Tokens{
		AccessToken: fmt.Sprintf("access-%d", len(r.refreshes)), AccessTokenExpiresAt: r.clock.now.Add(5 * time.Minute),
		RefreshToken: "refresh-token",
	}, nil
}

type signIns struct{}

func (signIns) LastSignIn(context.Context, int64) (time.Time, error) { return lastSignIn, nil }

// bankData is the bank. Each method asks for the access token one time for each page that it has.
type bankData struct {
	accounts     []domain.Account
	balances     []domain.Balance
	transactions map[string][]domain.Transaction
	err          error
	pages        int
	calls        []app.BankCall
	oldest       []time.Time
	tokens       []string
	// onCall runs at each call, as a request of the member does while the run is in progress.
	onCall func()
}

func (b *bankData) get(ctx context.Context, call app.BankCall) error {
	b.calls = append(b.calls, call)

	if b.onCall != nil {
		b.onCall()
	}

	for range max(b.pages, 1) {
		token, err := call.AccessToken(ctx)
		if err != nil {
			return err
		}

		b.tokens = append(b.tokens, token)
	}

	return b.err
}

func (b *bankData) Accounts(ctx context.Context, call app.BankCall) ([]domain.Account, error) {
	return b.accounts, b.get(ctx, call)
}

func (b *bankData) Balances(ctx context.Context, call app.BankCall) ([]domain.Balance, error) {
	return b.balances, b.get(ctx, call)
}

func (b *bankData) Transactions(
	ctx context.Context, call app.BankCall, id string, oldest time.Time,
) ([]domain.Transaction, error) {
	b.oldest = append(b.oldest, oldest)

	return b.transactions[id], b.get(ctx, call)
}

type collectionsTest struct {
	events    *collectingEvents
	tokens    memoryTokens
	refresher *refresher
	bank      *bankData
	clock     *clock
	runs      app.Collections
}

func newCollectionsTest(t *testing.T, scopes ...string) *collectionsTest {
	t.Helper()

	c := &collectionsTest{
		events: &collectingEvents{
			memoryEvents: &memoryEvents{streams: map[string][]eventsourcing.RecordedEvent{}},
			collected:    map[string]domain.CollectedData{},
		},
		tokens: memoryTokens{consentID: {
			CDRArrangementID: "arr-1", AccessToken: "access-of-the-token-response",
			AccessTokenExpiresAt: startTime.Add(5 * time.Minute), RefreshToken: "refresh-token",
		}},
		clock: &clock{now: startTime},
		bank: &bankData{
			accounts: []domain.Account{
				{BankAccountID: "acc-1", DisplayName: "Everyday", ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS"},
			},
			balances: []domain.Balance{{BankAccountID: "acc-1", CurrentBalance: "10.00", AvailableBalance: "10.00"}},
			transactions: map[string][]domain.Transaction{"acc-1": {
				{BankAccountID: "acc-1", TransactionID: "t-old", PostingDateTime: startTime.Add(-30 * 24 * time.Hour)},
				{BankAccountID: "acc-1", TransactionID: "t-new", PostingDateTime: startTime.Add(-time.Hour)},
			}},
		},
	}
	c.refresher = &refresher{clock: c.clock}
	c.runs = app.Collections{
		Store: c.events, Banks: banksOf{collectionBank}, Registrations: fakeRegistration{}, Tokens: c.tokens,
		Refresher: c.refresher, SignIns: signIns{}, Bank: c.bank, Collected: replacements{}, Now: c.clock.Now,
		Wait: c.clock.Wait,
	}

	if len(scopes) == 0 {
		scopes = []string{domain.ScopeAccountsBasic, domain.ScopeTransactions}
	}

	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.GiveConsent{
		ConsentID: consentID, MemberID: member,
		Choices: domain.ConsentChoices{BankBrandID: "wattle", Scopes: scopes, SharingDays: 90, ConsentVersion: 1},
	}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.GrantAuthorisation{
		CDRArrangementID: "arr-1", ExpiresAt: consentExpiresAt,
	}))

	return c
}

func (c *collectionsTest) run(
	t *testing.T, trigger domain.CollectionTrigger, customer *cdrclient.CustomerPresent,
) app.CollectionResult {
	t.Helper()

	result, err := c.runs.Run(t.Context(), app.CollectionRequest{
		ConsentID: consentID, Trigger: trigger, Customer: customer,
	})
	require.NoError(t, err)

	return result
}

func (c *collectionsTest) lastEvent(t *testing.T) domain.ConsentEvent {
	t.Helper()

	events := c.events.events(t)

	return events[len(events)-1]
}

// Verifies: DR-0916, DR-1003, DR-1006, DR-1007, DR-1009, DR-1010, DR-1011, DR-1014, DR-1015
func TestTheFirstRunStoresTheDataOfTheDefaultWindowWithTheTokenOfTheTokenResponse(t *testing.T) {
	c := newCollectionsTest(t)

	result := c.run(t, domain.TriggerFirst, &customer)

	assert.Equal(t, app.CollectionResult{Outcome: app.CollectionSucceeded}, result)
	assert.Empty(t, c.refresher.refreshes, "the first run uses the token of the token response")
	assert.Equal(t, []string{
		"access-of-the-token-response", "access-of-the-token-response", "access-of-the-token-response",
	}, c.bank.tokens)
	assert.Equal(t, []time.Time{{}}, c.bank.oldest)

	for _, call := range c.bank.calls {
		assert.Equal(t, resourceBaseURI, call.ResourceBaseURI)
		assert.Equal(t, lastSignIn, call.AuthDate)
		assert.Equal(t, &customer, call.Customer)
	}

	assert.Equal(t, domain.CollectedData{
		Accounts: c.bank.accounts, Balances: c.bank.balances, Transactions: c.bank.transactions["acc-1"],
	}, c.events.collected[consentID])
	assert.Equal(t, domain.CollectionSucceeded{
		StartedAt: startTime, EndedAt: startTime.Add(400 * time.Millisecond), Trigger: domain.TriggerFirst,
		Accounts: 1, Transactions: 2,
	}, c.lastEvent(t))
}

// Verifies: DR-1010
func TestARunGetsNoTransactionsWithoutTheTransactionScope(t *testing.T) {
	c := newCollectionsTest(t, domain.ScopeAccountsBasic)

	c.run(t, domain.TriggerFirst, &customer)

	assert.Empty(t, c.bank.oldest)
	assert.Empty(t, c.events.collected[consentID].Transactions)
}

// Verifies: DR-1002, DR-1009, DR-1012, DR-1018
func TestALaterRunRefreshesFirstAndGetsTheTransactionsFrom7DaysBeforeTheLastSuccessfulRun(t *testing.T) {
	c := newCollectionsTest(t)
	c.run(t, domain.TriggerFirst, &customer)

	c.clock.now = startTime.Add(24 * time.Hour)
	result := c.run(t, domain.TriggerScheduled, nil)

	assert.Equal(t, app.CollectionSucceeded, result.Outcome)
	require.Len(t, c.refresher.refreshes, 1)
	assert.Equal(t, cdrclient.Refresh{Issuer: bankIssuer, ClientID: bankClient, RefreshToken: "refresh-token"},
		c.refresher.refreshes[0])
	assert.Equal(t, []string{"access-1", "access-1", "access-1"}, c.bank.tokens[3:])
	assert.Equal(t, "access-1", c.tokens[consentID].AccessToken, "the run saves the refreshed token")
	assert.Nil(t, c.bank.calls[len(c.bank.calls)-1].Customer)

	windowStart := startTime.Add(-7 * 24 * time.Hour)
	assert.Equal(t, windowStart, c.bank.oldest[1])

	collected := c.events.collected[consentID]
	assert.Equal(t, windowStart, collected.WindowStart)
	assert.Equal(t, []domain.Transaction{c.bank.transactions["acc-1"][1]}, collected.Transactions,
		"the run keeps no transaction before its window")
}

// Verifies: DR-1345
func TestARunThatGetsAllTransactionsGetsTheDefaultWindowAndReplacesTheStoredTransactions(t *testing.T) {
	c := newCollectionsTest(t)
	c.run(t, domain.TriggerFirst, &customer)

	c.clock.now = startTime.Add(24 * time.Hour)
	result, err := c.runs.Run(t.Context(), app.CollectionRequest{
		ConsentID: consentID, Trigger: domain.TriggerMember, Full: true, Customer: &customer,
	})
	require.NoError(t, err)

	assert.Equal(t, app.CollectionSucceeded, result.Outcome)
	assert.True(t, c.bank.oldest[1].IsZero(), "no oldest-time, as for the first run")

	collected := c.events.collected[consentID]
	assert.True(t, collected.WindowStart.IsZero(), "the run replaces all the stored transactions")
	assert.Equal(t, c.bank.transactions["acc-1"], collected.Transactions)
}

// Verifies: DR-1013
func TestARunMakesAtMost5CallsEachSecondAnd100CallsWithEachAccessToken(t *testing.T) {
	c := newCollectionsTest(t, domain.ScopeAccountsBasic)
	c.bank.pages = 125

	c.run(t, domain.TriggerScheduled, nil)

	require.Len(t, c.bank.tokens, 250)
	assert.Len(t, c.refresher.refreshes, 3, "a refresh at the start and after each 100 calls")
	assert.Equal(t, "access-1", c.bank.tokens[99])
	assert.Equal(t, "access-2", c.bank.tokens[100])
	assert.Equal(t, "access-3", c.bank.tokens[200])
	assert.Equal(t, startTime.Add(249*200*time.Millisecond), c.clock.now)
}

// Verifies: DR-1009
func TestAFirstRunRefreshesATokenThatExpiresBeforeTheCall(t *testing.T) {
	c := newCollectionsTest(t)
	c.clock.now = startTime.Add(5*time.Minute - 10*time.Second)

	c.run(t, domain.TriggerFirst, &customer)

	assert.Len(t, c.refresher.refreshes, 1)
	assert.Equal(t, "access-1", c.bank.tokens[0])
}

// Verifies: DR-1016, DR-1019, DR-1020, DR-1021
func TestEachFailedRunRecordsItsReasonAndChangesNoData(t *testing.T) {
	revoked := &cdrclient.ResponseError{Status: http.StatusForbidden, Codes: []string{cds.RevokedConsent.Code}}
	inactive := &cdrclient.ResponseError{Status: http.StatusForbidden, Codes: []string{cds.ADRStatusNotActive.Code}}

	for name, tc := range map[string]struct {
		refreshErr, bankErr error
		want                domain.CollectionFailure
	}{
		"invalid_grant": {
			refreshErr: fmt.Errorf("%w: status 400", cdrclient.ErrGrantEnded), want: domain.ArrangementEnded,
		},
		"revoked consent": {bankErr: revoked, want: domain.ArrangementEnded},
		"unauthorized_client": {
			refreshErr: &cdrclient.ResponseError{Status: http.StatusBadRequest, Code: "unauthorized_client"},
			want:       domain.SoftwareProductNotActive,
		},
		"ADR not active": {bankErr: inactive, want: domain.SoftwareProductNotActive},
		"status 503": {
			bankErr: &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}, want: domain.BankUnavailable,
		},
		"no answer": {
			bankErr: &url.Error{Op: "Get", Err: errors.New("connection refused")}, want: domain.BankUnavailable,
		},
		"the job timeout": {bankErr: context.DeadlineExceeded, want: domain.BankUnavailable},
		"data not valid":  {bankErr: app.ErrResponseNotValid, want: domain.ResponseNotValid},
		"a different x-v": {bankErr: cdrclient.ErrInvalidResourceResponse, want: domain.ResponseNotValid},
		"an ID token":     {refreshErr: cdrclient.ErrInvalidIDToken, want: domain.ResponseNotValid},
		"status 401": {
			bankErr: &cdrclient.ResponseError{Status: http.StatusUnauthorized}, want: domain.ResponseNotValid,
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCollectionsTest(t)
			c.refresher.err, c.bank.err = tc.refreshErr, tc.bankErr

			result := c.run(t, domain.TriggerScheduled, nil)

			assert.Equal(t, app.CollectionResult{Outcome: app.CollectionFailed, Failure: tc.want}, result)
			assert.Equal(t, domain.CollectionFailed{
				StartedAt: startTime, EndedAt: c.clock.now, Trigger: domain.TriggerScheduled, Reason: tc.want,
			}, c.lastEvent(t))
			assert.Empty(t, c.events.collected, "a failed run changes no stored data")
		})
	}
}

// Verifies: DR-1021, DR-1025
func TestAConnectionThatNeedsAttentionOrExpiredHasNoRun(t *testing.T) {
	c := newCollectionsTest(t)
	c.refresher.err = cdrclient.ErrGrantEnded
	c.run(t, domain.TriggerScheduled, nil)
	c.refresher.err = nil
	calls := len(c.bank.calls)

	assert.Equal(t, app.CollectionResult{Outcome: app.CollectionSkipped}, c.run(t, domain.TriggerMember, &customer))
	assert.Len(t, c.bank.calls, calls)

	expired := newCollectionsTest(t)
	require.NoError(t, app.ConsentType.Execute(t.Context(), expired.events, consentID, domain.ExpireConsent{
		At: startTime.Add(91 * 24 * time.Hour),
	}))

	assert.Equal(t, app.CollectionSkipped, expired.run(t, domain.TriggerScheduled, nil).Outcome)
	assert.Empty(t, expired.bank.calls)
}

// Verifies: DR-1249
func TestARunStartsNoCallFromTheExpiryTimeAlsoBeforeTheRecordOfTheExpiry(t *testing.T) {
	c := newCollectionsTest(t)
	c.clock.now = consentExpiresAt.Add(time.Second)

	assert.Equal(t, app.CollectionSkipped, c.run(t, domain.TriggerScheduled, nil).Outcome)
	assert.Empty(t, c.bank.calls)
	assert.IsType(t, domain.AuthorisationGranted{}, c.lastEvent(t), "no outcome is recorded")
}

// Verifies: DR-1016
func TestAFailureOfTheDataRecipientRecordsNoOutcome(t *testing.T) {
	c := newCollectionsTest(t)
	delete(c.tokens, consentID)

	_, err := c.runs.Run(t.Context(), app.CollectionRequest{ConsentID: consentID, Trigger: domain.TriggerScheduled})

	require.Error(t, err)
	assert.Len(t, c.events.events(t), 2)

	stopped, cancel := context.WithCancel(t.Context())
	cancel()

	c = newCollectionsTest(t)
	c.bank.err = context.Canceled
	_, err = c.runs.Run(stopped, app.CollectionRequest{ConsentID: consentID, Trigger: domain.TriggerScheduled})

	require.ErrorIs(t, err, context.Canceled, "a stop of the service is not a failure of the bank")
	assert.Len(t, c.events.events(t), 2)
}

// Verifies: DR-1016
func TestARunThatUsedAllTheTimeOfItsJobStillRecordsItsOutcome(t *testing.T) {
	c := newCollectionsTest(t)

	ctx, cancel := context.WithTimeout(t.Context(), time.Nanosecond)
	defer cancel()

	<-ctx.Done()

	c.bank.err = ctx.Err()
	result, err := c.runs.Run(ctx, app.CollectionRequest{ConsentID: consentID, Trigger: domain.TriggerScheduled})

	require.NoError(t, err)
	assert.Equal(t, domain.BankUnavailable, result.Failure)
	assert.IsType(t, domain.CollectionFailed{}, c.lastEvent(t))
}

func (c *collectionsTest) withdraw(t *testing.T) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.WithdrawConsent{
		Method: domain.WithdrawnOnDashboard, At: c.clock.now,
	}))
}

// Verifies: DR-1197, DR-1025
func TestARunInProgressAtAWithdrawalStoresNoData(t *testing.T) {
	c := newCollectionsTest(t)
	c.bank.onCall = func() {
		c.bank.onCall = nil
		c.withdraw(t)
	}

	result := c.run(t, domain.TriggerScheduled, nil)

	assert.Equal(t, app.CollectionResult{Outcome: app.CollectionSkipped}, result)
	assert.Empty(t, c.events.collected)
	assert.IsType(t, domain.ConsentWithdrawn{}, c.lastEvent(t), "no run after the withdrawal")

	calls := len(c.bank.calls)
	assert.Equal(t, app.CollectionSkipped, c.run(t, domain.TriggerMember, &customer).Outcome)
	assert.Len(t, c.bank.calls, calls, "no run starts after the withdrawal")
}

// Verifies: DR-1197
func TestARunWhoseRecordMeetsAWithdrawalStoresNoData(t *testing.T) {
	for name, set := range map[string]func(c *collectionsTest){
		"succeeded": func(*collectionsTest) {},
		"failed": func(c *collectionsTest) {
			c.bank.err = &cdrclient.ResponseError{Status: http.StatusServiceUnavailable}
		},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCollectionsTest(t)
			set(c)
			c.events.beforeAppend = func() { c.withdraw(t) }

			result := c.run(t, domain.TriggerScheduled, nil)

			assert.Equal(t, app.CollectionResult{Outcome: app.CollectionSkipped}, result)
			assert.Empty(t, c.events.collected)
			assert.IsType(t, domain.ConsentWithdrawn{}, c.lastEvent(t))
		})
	}
}
