package app_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	member      = int64(42)
	sessionID   = "session-of-the-member"
	consentID   = "0f7d3c1e-5b2a-4c8d-9e6f-1a2b3c4d5e6f"
	bankIssuer  = "https://wattle-bank:8081"
	bankClient  = "client-at-wattle"
	consentURI  = "https://localhost:8585/connect/callback"
	flowState   = "state-of-the-flow"
	flowNonce   = "nonce-of-the-flow"
	flowVerify  = "verifier-of-the-flow"
	authoriseAt = "https://localhost:8181/authorize?client_id=client-at-wattle&request_uri=urn:1"
)

var (
	consentBank = domain.Bank{BrandID: "wattle", Name: "Wattle Bank", Issuer: bankIssuer}
	startTime   = time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC)
)

type memoryEvents struct {
	mu      sync.Mutex
	streams map[string][]eventsourcing.RecordedEvent
}

func (s *memoryEvents) Read(_ context.Context, streamType, streamID string) ([]eventsourcing.RecordedEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.streams[streamType+"/"+streamID]), nil
}

func (s *memoryEvents) Append(_ context.Context, appends ...eventsourcing.Append) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, a := range appends {
		key := a.StreamType + "/" + a.StreamID
		if int64(len(s.streams[key])) != a.ExpectedVersion {
			return eventsourcing.ErrVersionConflict
		}

		for _, data := range a.Events {
			s.streams[key] = append(s.streams[key], eventsourcing.RecordedEvent{
				EventData: data, StreamVersion: int64(len(s.streams[key]) + 1),
			})
		}
	}

	return nil
}

func (s *memoryEvents) events(t *testing.T) []domain.ConsentEvent {
	t.Helper()

	recorded, err := s.Read(t.Context(), app.ConsentType.StreamType, consentID)
	require.NoError(t, err)

	events := make([]domain.ConsentEvent, 0, len(recorded))

	for _, r := range recorded {
		e, err := app.ConsentType.Codec.Decode(r.EventData)
		require.NoError(t, err)

		events = append(events, e)
	}

	return events
}

type memoryFlows struct {
	flows map[string]app.Flow
	ended map[string]time.Time
}

func (m *memoryFlows) RecordFlow(_ context.Context, record app.FlowRecord) error {
	m.flows[record.ConsentID] = app.Flow{FlowRecord: record}

	return nil
}

func (m *memoryFlows) SaveFlowSecrets(_ context.Context, id string, secrets app.FlowSecrets) error {
	f := m.flows[id]
	f.FlowSecrets = secrets
	m.flows[id] = f

	return nil
}

func (m *memoryFlows) OpenFlow(_ context.Context, stateHash []byte) (app.Flow, bool, error) {
	for id, f := range m.flows {
		if _, ended := m.ended[id]; !ended && string(f.StateHash) == string(stateHash) {
			return f, true, nil
		}
	}

	return app.Flow{}, false, nil
}

func (m *memoryFlows) EndFlow(_ context.Context, id string, at time.Time) (bool, error) {
	if _, ended := m.ended[id]; ended {
		return false, nil
	}

	m.ended[id] = at

	return true, nil
}

type memoryTokens map[string]app.ConnectionTokens

func (m memoryTokens) SaveTokens(_ context.Context, id string, tokens app.ConnectionTokens) error {
	m[id] = tokens

	return nil
}

type banksOf []domain.Bank

func (b banksOf) Bank(id string) (domain.Bank, bool) {
	i := slices.IndexFunc(b, func(bank domain.Bank) bool { return bank.BrandID == id })
	if i < 0 {
		return domain.Bank{}, false
	}

	return b[i], true
}

type fakeRegistration struct{ err error }

func (f fakeRegistration) Ensure(context.Context, domain.Bank) (string, error) {
	return bankClient, f.err
}

// fakeBank is the CDR client library and the bank. It accepts each response, and returns its result.
type fakeBank struct {
	parErr      error
	responseErr error
	response    cdrclient.AuthorisationResponse
	tokensErr   error
	pushed      []cdrclient.AuthorisationRequest
	checks      []cdrclient.ResponseCheck
	exchanges   []cdrclient.CodeExchange
}

func (f *fakeBank) PushAuthorisationRequest(
	_ context.Context, req cdrclient.AuthorisationRequest,
) (cdrclient.AuthorisationFlow, error) {
	f.pushed = append(f.pushed, req)

	return cdrclient.AuthorisationFlow{
		AuthorisationURL: authoriseAt, State: flowState, Nonce: flowNonce, CodeVerifier: flowVerify,
	}, f.parErr
}

func (f *fakeBank) ValidateAuthorisationResponse(
	_ context.Context, _ string, check cdrclient.ResponseCheck,
) (cdrclient.AuthorisationResponse, error) {
	f.checks = append(f.checks, check)

	return f.response, f.responseErr
}

func (f *fakeBank) ExchangeCode(_ context.Context, exchange cdrclient.CodeExchange) (cdrclient.Tokens, error) {
	f.exchanges = append(f.exchanges, exchange)

	return cdrclient.Tokens{
		AccessToken: "access", AccessTokenExpiresAt: startTime.Add(5 * time.Minute), RefreshToken: "refresh",
		CDRArrangementID: "arrangement-1",
	}, f.tokensErr
}

type consentsTest struct {
	consents app.Consents
	events   *memoryEvents
	flows    *memoryFlows
	tokens   memoryTokens
	bank     *fakeBank
	receipts *sentReceipts
	now      time.Time
}

// sentReceipts records the consent of each call to SendDue, and returns err.
type sentReceipts struct {
	consents []string
	err      error
}

func (r *sentReceipts) SendDue(_ context.Context, consentID string) error {
	r.consents = append(r.consents, consentID)

	return r.err
}

func newConsentsTest() *consentsTest {
	c := &consentsTest{
		events:   &memoryEvents{streams: map[string][]eventsourcing.RecordedEvent{}},
		flows:    &memoryFlows{flows: map[string]app.Flow{}, ended: map[string]time.Time{}},
		tokens:   memoryTokens{},
		bank:     &fakeBank{response: cdrclient.AuthorisationResponse{Code: "code-1"}},
		receipts: &sentReceipts{},
		now:      startTime,
	}
	c.consents = app.Consents{
		Store: c.events, Flows: c.flows, Tokens: c.tokens, Banks: banksOf{consentBank},
		Registrations: fakeRegistration{}, CDR: c.bank, Receipts: c.receipts, RedirectURI: consentURI,
		NewID: func() string { return consentID }, Now: func() time.Time { return c.now },
	}

	return c
}

var session = app.Session{MemberID: member, ID: sessionID}

func form() domain.ConsentForm {
	return domain.ConsentForm{
		BankBrandID: "wattle", Transactions: true, SharingPeriodDays: 90, ConsentVersion: domain.ConsentTextVersion,
	}
}

func (c *consentsTest) give(t *testing.T) {
	t.Helper()

	id, err := c.consents.Give(t.Context(), member, customer, form())
	require.NoError(t, err)
	require.Equal(t, consentID, id)
}

func (c *consentsTest) start(t *testing.T) {
	t.Helper()

	c.give(t)

	_, err := c.consents.Start(t.Context(), session, consentID)
	require.NoError(t, err)
}

// response is a JWT with the state, as the bank signs it. The fake bank does the validation.
func response(t *testing.T, state string) string {
	t.Helper()

	key, err := authserver.NewSigningKey()
	require.NoError(t, err)

	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.PS256, Key: key.Key}, nil)
	require.NoError(t, err)

	token, err := jwt.Signed(signer).Claims(map[string]any{"state": state}).Serialize()
	require.NoError(t, err)

	return token
}

func sha(value string) []byte {
	sum := sha256.Sum256([]byte(value))

	return sum[:]
}

var customer = cdrclient.CustomerPresent{
	IPAddress: "192.0.2.10", UserAgent: "Mozilla/5.0 Firefox/146.0", Accept: "application/json",
	AcceptLanguage: "en-AU",
}

// Verifies: DR-0823, DR-0827, DR-0831, DR-0833
func TestAConsentRecordsItsChoicesAndTheRecordOfItsFlow(t *testing.T) {
	c := newConsentsTest()

	c.give(t)

	assert.Equal(t, []domain.ConsentEvent{domain.ConsentGiven{
		ConsentID: consentID, MemberID: member, BankBrandID: "wattle",
		Scopes: []string{"bank:accounts.basic:read", "bank:transactions:read"}, SharingDays: 90,
		ConsentVersion: domain.ConsentTextVersion,
	}}, c.events.events(t))
	assert.Equal(t, app.FlowRecord{
		ConsentID: consentID, MemberID: member, Customer: customer,
		Scopes: []string{"openid", "bank:accounts.basic:read", "bank:transactions:read"}, SharingDays: 90,
		StartedAt: startTime,
	}, c.flows.flows[consentID].FlowRecord)
}

// Verifies: DR-0822, DR-0719
func TestAConsentWithNoSharingPeriodOrABankThatIsNotOfferedRecordsNothing(t *testing.T) {
	c := newConsentsTest()

	noPeriod := form()
	noPeriod.SharingPeriodDays = 0
	_, err := c.consents.Give(t.Context(), member, customer, noPeriod)
	require.ErrorAs(t, err, new(domain.ValidationError))

	otherBank := form()
	otherBank.BankBrandID = "closed"
	_, err = c.consents.Give(t.Context(), member, customer, otherBank)
	require.ErrorIs(t, err, app.ErrBankNotOffered)

	assert.Empty(t, c.events.events(t))
	assert.Empty(t, c.flows.flows)
}

// Verifies: DR-0900, DR-0901, DR-0902, DR-0903, DR-0904, DR-0820
func TestTheStartPushesTheRequestAndKeepsTheSecretsOfTheFlowOnTheServer(t *testing.T) {
	c := newConsentsTest()
	c.give(t)

	url, err := c.consents.Start(t.Context(), session, consentID)

	require.NoError(t, err)
	assert.Equal(t, authoriseAt, url)
	assert.Equal(t, []cdrclient.AuthorisationRequest{{
		Issuer: bankIssuer, ClientID: bankClient, RedirectURI: consentURI,
		Scopes:          []string{"openid", "bank:accounts.basic:read", "bank:transactions:read"},
		SharingDuration: 90 * 24 * time.Hour,
	}}, c.bank.pushed)
	assert.Equal(t, app.FlowSecrets{
		SessionHash: sha(sessionID), StateHash: sha(flowState), Nonce: flowNonce, CodeVerifier: flowVerify,
		Issuer: bankIssuer, ClientID: bankClient,
	}, c.flows.flows[consentID].FlowSecrets)
}

// Verifies: DR-0729, DR-0905, DR-0840
func TestAFailedRegistrationOrPushedRequestRecordsAFlowWithNoAuthorisation(t *testing.T) {
	tests := []struct {
		name string
		set  func(c *consentsTest)
		code string
	}{
		{name: "registration", code: "registration_failed", set: func(c *consentsTest) {
			c.consents.Registrations = fakeRegistration{err: errors.New("the bank refused the registration")}
		}},
		{name: "pushed request", code: "par_failed", set: func(c *consentsTest) {
			c.bank.parErr = errors.New("the bank refused the request")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newConsentsTest()
			tc.set(c)
			c.give(t)

			_, err := c.consents.Start(t.Context(), session, consentID)

			require.ErrorIs(t, err, app.ErrBankNotAvailable)
			assert.Equal(t, domain.AuthorisationNotGranted{ErrorCode: tc.code}, c.events.events(t)[1])
		})
	}
}

func TestOnlyTheMemberOfAConsentStartsItsFlow(t *testing.T) {
	c := newConsentsTest()
	c.give(t)

	_, err := c.consents.Start(t.Context(), app.Session{MemberID: 7, ID: sessionID}, consentID)

	require.ErrorIs(t, err, domain.ErrConsentNotFound)
	assert.Empty(t, c.bank.pushed)
}

// Verifies: DR-0912, DR-0913, DR-0914, DR-0916, DR-0831
func TestAValidCodeGivesAConnectionWithTheTokensInATable(t *testing.T) {
	c := newConsentsTest()
	c.start(t)
	c.now = startTime.Add(3 * time.Minute)

	result, err := c.consents.Complete(t.Context(), session, response(t, flowState))

	require.NoError(t, err)
	assert.Equal(t, app.CallbackResult{Outcome: app.OutcomeConnected, BankBrandID: "wattle"}, result)
	assert.Equal(t, []cdrclient.ResponseCheck{{Issuer: bankIssuer, ClientID: bankClient, State: flowState}},
		c.bank.checks)
	assert.Equal(t, []cdrclient.CodeExchange{{
		Issuer: bankIssuer, ClientID: bankClient, RedirectURI: consentURI, Code: "code-1", CodeVerifier: flowVerify,
		Nonce: flowNonce, SharingDuration: 90 * 24 * time.Hour,
	}}, c.bank.exchanges)

	expires := c.now.Add(90 * 24 * time.Hour)
	assert.Equal(t, app.ConnectionTokens{
		CDRArrangementID: "arrangement-1", AccessToken: "access", AccessTokenExpiresAt: startTime.Add(5 * time.Minute),
		RefreshToken: "refresh", RefreshTokenExpiresAt: expires,
	}, c.tokens[consentID])
	assert.Equal(t, domain.AuthorisationGranted{CDRArrangementID: "arrangement-1", ExpiresAt: expires},
		c.events.events(t)[1])
	assert.Contains(t, c.flows.ended, consentID)
}

// Verifies: DR-0910, DR-0911, DR-0915, DR-0840
func TestAnErrorOfTheBankOrAFailedTokenExchangeGivesNoConnection(t *testing.T) {
	tests := []struct {
		name    string
		set     func(b *fakeBank)
		outcome app.CallbackOutcome
		code    string
	}{
		{name: "cancelled", outcome: app.OutcomeCancelled, code: "access_denied", set: func(b *fakeBank) {
			b.response = cdrclient.AuthorisationResponse{Error: "access_denied"}
		}},
		{name: "another error", outcome: app.OutcomeNotAuthorised, code: "server_error", set: func(b *fakeBank) {
			b.response = cdrclient.AuthorisationResponse{Error: "server_error"}
		}},
		{name: "token exchange", outcome: app.OutcomeFailed, code: "token_failed", set: func(b *fakeBank) {
			b.tokensErr = cdrclient.ErrInvalidIDToken
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newConsentsTest()
			tc.set(c.bank)
			c.start(t)

			result, err := c.consents.Complete(t.Context(), session, response(t, flowState))

			require.NoError(t, err)
			assert.Equal(t, tc.outcome, result.Outcome)
			assert.Equal(t, domain.AuthorisationNotGranted{ErrorCode: tc.code}, c.events.events(t)[1])
			assert.Empty(t, c.tokens)
		})
	}
}

// Verifies: DR-0907, DR-0908, DR-0909, DR-0837
func TestACallbackThatIsNotValidCompletesNoFlow(t *testing.T) {
	tests := []struct {
		name     string
		set      func(c *consentsTest)
		session  app.Session
		response string
	}{
		{
			name:     "a response that the library refuses",
			session:  session,
			response: flowState,
			set: func(c *consentsTest) {
				c.bank.responseErr = cdrclient.ErrInvalidResponse
			},
		},
		{name: "a different session", session: app.Session{MemberID: member, ID: "other"}, response: flowState},
		{name: "a different member", session: app.Session{MemberID: 7, ID: sessionID}, response: flowState},
		{name: "an unknown state", session: session, response: "other-state"},
		{name: "after 30 minutes", session: session, response: flowState, set: func(c *consentsTest) {
			c.now = startTime.Add(30*time.Minute + time.Second)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := newConsentsTest()
			c.start(t)

			if tc.set != nil {
				tc.set(c)
			}

			_, err := c.consents.Complete(t.Context(), tc.session, response(t, tc.response))

			require.ErrorIs(t, err, app.ErrInvalidCallback)
			assert.Len(t, c.events.events(t), 1, "no outcome")
			assert.NotContains(t, c.flows.ended, consentID)
		})
	}

	t.Run("a second callback", func(t *testing.T) {
		c := newConsentsTest()
		c.start(t)
		_, err := c.consents.Complete(t.Context(), session, response(t, flowState))
		require.NoError(t, err)

		_, err = c.consents.Complete(t.Context(), session, response(t, flowState))

		require.ErrorIs(t, err, app.ErrInvalidCallback)
		assert.Len(t, c.bank.exchanges, 1)
	})

	t.Run("not a JWT", func(t *testing.T) {
		c := newConsentsTest()
		c.start(t)

		_, err := c.consents.Complete(t.Context(), session, "not-a-jwt")

		require.ErrorIs(t, err, app.ErrInvalidCallback)
	})
}
