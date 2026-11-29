package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// FlowLifetime is the longest time from the consent to the callback (services/datarecipient/design/consent.md,
// DR-0837).
const FlowLifetime = 30 * time.Minute

// ConsentType has one stream for each consent, whose stream ID is the consent ID.
var ConsentType = eventsourcing.AggregateType[domain.ConsentState, domain.ConsentCommand, domain.ConsentEvent]{
	StreamType: "consent",
	Handle:     domain.HandleConsent,
	Apply:      domain.ApplyConsent,
	Codec:      consentCodec(),
}

func consentCodec() *eventsourcing.JSONCodec[domain.ConsentEvent] {
	c := eventsourcing.NewJSONCodec[domain.ConsentEvent]()
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.ConsentGiven](c, "ConsentGiven")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.AuthorisationGranted](c, "AuthorisationGranted")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.AuthorisationNotGranted](c, "AuthorisationNotGranted")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.ConsentExpired](c, "ConsentExpired")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.ConsentWithdrawn](c, "ConsentWithdrawn")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.CollectionEndedByBank](c, "CollectionEndedByBank")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.ConsentDataDeleted](c, "ConsentDataDeleted")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.CollectionSucceeded](c, "CollectionSucceeded")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.CollectionFailed](c, "CollectionFailed")
	eventsourcing.RegisterJSON[domain.ConsentEvent, domain.NotificationSent](c, "NotificationSent")

	return c
}

var (
	ErrBankNotOffered = errors.New("the web app does not offer the bank")
	// ErrNotReplaceable is a consent to replace that is not a connection of the member that needs attention.
	ErrNotReplaceable = errors.New("the member has no connection to replace with the ID")
	// ErrBankNotAvailable is a registration or a pushed authorisation request that failed.
	ErrBankNotAvailable = errors.New("the bank cannot be connected now")
	// ErrInvalidCallback is a callback that completes no flow: not valid, not of the session, used or too late.
	ErrInvalidCallback = errors.New("the callback completes no authorisation flow")
)

// FlowRecord is the record of an authorisation flow (services/datarecipient/design/consent.md, DR-0833).
type FlowRecord struct {
	ConsentID string
	MemberID  int64
	// Customer has the client IP of the record, and the headers of the member for the first collection run.
	Customer    cdrclient.CustomerPresent
	Scopes      []string
	SharingDays int
	StartedAt   time.Time
}

// FlowSecrets are the values of a flow that the browser does not get. The hashes are SHA-256.
type FlowSecrets struct {
	SessionHash  []byte
	StateHash    []byte
	Nonce        string
	CodeVerifier string
	Issuer       string
	ClientID     string
}

type Flow struct {
	FlowRecord
	FlowSecrets
}

type FlowStore interface {
	RecordFlow(ctx context.Context, record FlowRecord) error
	SaveFlowSecrets(ctx context.Context, consentID string, secrets FlowSecrets) error
	// OpenFlow gives the flow with the state hash that has not ended.
	OpenFlow(ctx context.Context, stateHash []byte) (Flow, bool, error)
	// EndFlow removes the secrets. It gives false when the flow ended before, so that one callback only completes it.
	EndFlow(ctx context.Context, consentID string, at time.Time) (bool, error)
}

type ConnectionTokens struct {
	CDRArrangementID      string
	AccessToken           string
	AccessTokenExpiresAt  time.Time
	RefreshToken          string
	RefreshTokenExpiresAt time.Time
}

type TokenStore interface {
	SaveTokens(ctx context.Context, consentID string, tokens ConnectionTokens) error
}

// Connection is a consent with an authorisation.
type Connection struct {
	ConsentID    string
	BankBrandID  string
	AuthorisedAt time.Time
	ExpiresAt    time.Time
	// LastCollectedAt is nil before the first successful collection run.
	LastCollectedAt *time.Time
	// LastRunAt is the end of the last run with either outcome, and nil before the first run.
	LastRunAt *time.Time
	// Collecting is true until the first run of the connection ends (DR-1103), or until a notice of the bank.
	Collecting     bool
	NeedsAttention bool
	// EndedByBank is true after a notice of the bank, which ends the collection consent only (DR-1258).
	EndedByBank        bool
	LastRunFailed      bool
	TransactionsShared bool
	Accounts           []CollectedAccount
}

type ConnectionReader interface {
	// Connections gives the current connections of the member at the time, the newest first, each with its
	// collected accounts.
	Connections(ctx context.Context, memberID int64, at time.Time) ([]Connection, error)
	// Account gives false for an account that is not of a current connection of the member at the time.
	Account(ctx context.Context, memberID int64, at time.Time, accountID string) (CollectedAccount, bool, error)
	Transactions(
		ctx context.Context, memberID int64, at time.Time, accountID string, page PageRequest,
	) (TransactionPage, error)
	// ConsentRecords gives each consent of the member, current and ended, the newest time of the consent first.
	ConsentRecords(ctx context.Context, memberID int64) ([]ConsentRecord, error)
}

type Authoriser interface {
	PushAuthorisationRequest(
		ctx context.Context,
		req cdrclient.AuthorisationRequest,
	) (cdrclient.AuthorisationFlow, error)
	ValidateAuthorisationResponse(
		ctx context.Context, response string, check cdrclient.ResponseCheck,
	) (cdrclient.AuthorisationResponse, error)
	ExchangeCode(ctx context.Context, exchange cdrclient.CodeExchange) (cdrclient.Tokens, error)
}

type OfferedBanks interface {
	Bank(bankBrandID string) (domain.Bank, bool)
}

type BankRegistration interface {
	Ensure(ctx context.Context, bank domain.Bank) (string, error)
}

type CallbackOutcome string

const (
	OutcomeConnected     CallbackOutcome = "connected"
	OutcomeCancelled     CallbackOutcome = "cancelled"
	OutcomeNotAuthorised CallbackOutcome = "notAuthorised"
	OutcomeFailed        CallbackOutcome = "failed"
)

type CallbackResult struct {
	Outcome     CallbackOutcome
	BankBrandID string
	// Withdrawal is the end of the connection that the new connection replaces, or zero.
	Withdrawal WithdrawalResult
	// ReceiptError is a CDR receipt that did not go, which the job sends later (DR-1286, DR-1287).
	ReceiptError error
}

// Receipts sends the CDR receipts that a consent needs, in the request that records its fact (DR-1286).
type Receipts interface {
	SendDue(ctx context.Context, consentID string) error
}

type ReplacedConnections interface {
	WithdrawReplaced(ctx context.Context, consentID, replacedBy string, at time.Time) WithdrawalResult
}

type Session struct {
	MemberID int64
	ID       string
}

type Consents struct {
	Store         eventsourcing.Store
	Flows         FlowStore
	Tokens        TokenStore
	Connections   ConnectionReader
	Banks         OfferedBanks
	Registrations BankRegistration
	CDR           Authoriser
	Runs          RunStarter
	Withdrawals   ReplacedConnections
	Receipts      Receipts
	DashboardUses DashboardUses
	RedirectURI   string
	NewID         func() string
	Now           func() time.Time
}

// Give records the consent and the record of its flow, and gives the consent ID. It gives a domain.ValidationError
// for choices that do not obey the rules, ErrBankNotOffered and ErrNotReplaceable.
func (c Consents) Give(
	ctx context.Context, memberID int64, customer cdrclient.CustomerPresent, form domain.ConsentForm,
) (string, error) {
	if _, ok := c.Banks.Bank(form.BankBrandID); !ok {
		return "", ErrBankNotOffered
	}

	choices, err := domain.NewConsentChoices(form)
	if err != nil {
		return "", err
	}

	if form.ReplacesConsentID != "" {
		if err := c.checkReplaceable(ctx, memberID, form); err != nil {
			return "", err
		}
	}

	consentID := c.NewID()

	if err := c.Flows.RecordFlow(ctx, FlowRecord{
		ConsentID: consentID, MemberID: memberID, Customer: customer, Scopes: choices.RequestScopes(),
		SharingDays: choices.SharingDays, StartedAt: c.Now(),
	}); err != nil {
		return "", fmt.Errorf("record the flow: %w", err)
	}

	err = ConsentType.Execute(ctx, c.Store, consentID, domain.GiveConsent{
		ConsentID: consentID, MemberID: memberID, Choices: choices, Replaces: form.ReplacesConsentID,
	})
	if err != nil {
		return "", fmt.Errorf("record the consent: %w", err)
	}

	return consentID, nil
}

func (c Consents) checkReplaceable(ctx context.Context, memberID int64, form domain.ConsentForm) error {
	replaced, _, err := ConsentType.Load(ctx, c.Store, form.ReplacesConsentID)
	if err != nil {
		return fmt.Errorf("load the consent to replace: %w", err)
	}

	if !replaced.ReplaceableBy(memberID, form.BankBrandID) {
		return ErrNotReplaceable
	}

	return nil
}

// Start pushes the authorisation request of the consent, and gives the URL of the authorisation endpoint. It gives
// domain.ErrConsentNotFound for a consent of a different member or with an outcome, and ErrBankNotAvailable.
func (c Consents) Start(ctx context.Context, session Session, consentID string) (string, error) {
	state, err := c.pendingConsent(ctx, session.MemberID, consentID)
	if err != nil {
		return "", err
	}

	bank, ok := c.Banks.Bank(state.Choices.BankBrandID)
	if !ok {
		return "", c.notAvailable(ctx, consentID, domain.FlowPARFailed, ErrBankNotOffered)
	}

	clientID, err := c.Registrations.Ensure(ctx, bank)
	if err != nil {
		return "", c.notAvailable(ctx, consentID, domain.FlowRegistrationFailed, err)
	}

	flow, err := c.CDR.PushAuthorisationRequest(ctx, cdrclient.AuthorisationRequest{
		Issuer: bank.Issuer, ClientID: clientID, RedirectURI: c.RedirectURI, Scopes: state.Choices.RequestScopes(),
		SharingDuration: state.Choices.SharingDuration(),
	})
	if err != nil {
		return "", c.notAvailable(ctx, consentID, domain.FlowPARFailed, err)
	}

	if err := c.Flows.SaveFlowSecrets(ctx, consentID, FlowSecrets{
		SessionHash: hash(session.ID), StateHash: hash(flow.State), Nonce: flow.Nonce,
		CodeVerifier: flow.CodeVerifier, Issuer: bank.Issuer, ClientID: clientID,
	}); err != nil {
		return "", fmt.Errorf("save the flow: %w", err)
	}

	return flow.AuthorisationURL, nil
}

func (c Consents) pendingConsent(ctx context.Context, memberID int64, consentID string) (domain.ConsentState, error) {
	state, _, err := ConsentType.Load(ctx, c.Store, consentID)
	if err != nil {
		return domain.ConsentState{}, fmt.Errorf("load the consent: %w", err)
	}

	if !state.Given || state.MemberID != memberID || state.Outcome != domain.ConsentPending {
		return domain.ConsentState{}, domain.ErrConsentNotFound
	}

	return state, nil
}

// notAvailable records the flow with no authorisation, and gives ErrBankNotAvailable with the cause.
func (c Consents) notAvailable(ctx context.Context, consentID, code string, cause error) error {
	if err := c.refuse(ctx, consentID, code); err != nil {
		return err
	}

	return fmt.Errorf("%w: %w", ErrBankNotAvailable, cause)
}

func (c Consents) refuse(ctx context.Context, consentID, code string) error {
	if err := ConsentType.Execute(ctx, c.Store, consentID, domain.RefuseAuthorisation{ErrorCode: code}); err != nil {
		return fmt.Errorf("record the flow with no authorisation: %w", err)
	}

	return nil
}

// Complete validates the authorisation response of the callback and completes its flow. It gives ErrInvalidCallback
// for a callback that completes no flow.
func (c Consents) Complete(ctx context.Context, session Session, response string) (CallbackResult, error) {
	flow, flowState, err := c.flowOf(ctx, session, response)
	if err != nil {
		return CallbackResult{}, err
	}

	state, _, err := ConsentType.Load(ctx, c.Store, flow.ConsentID)
	if err != nil {
		return CallbackResult{}, fmt.Errorf("load the consent: %w", err)
	}

	result, err := c.CDR.ValidateAuthorisationResponse(ctx, response, cdrclient.ResponseCheck{
		Issuer: flow.Issuer, ClientID: flow.ClientID, State: flowState,
	})
	if errors.Is(err, cdrclient.ErrInvalidResponse) {
		return CallbackResult{}, fmt.Errorf("%w: %w", ErrInvalidCallback, err)
	}

	if err != nil {
		return CallbackResult{}, fmt.Errorf("validate the authorisation response: %w", err)
	}

	ended, err := c.Flows.EndFlow(ctx, flow.ConsentID, c.Now())
	if err != nil {
		return CallbackResult{}, fmt.Errorf("end the flow: %w", err)
	}

	if !ended {
		return CallbackResult{}, fmt.Errorf("%w: the flow ended before", ErrInvalidCallback)
	}

	bank := state.Choices.BankBrandID

	if result.Error != "" {
		if err := c.refuse(ctx, flow.ConsentID, result.Error); err != nil {
			return CallbackResult{}, err
		}

		if result.Error == "access_denied" {
			return CallbackResult{Outcome: OutcomeCancelled, BankBrandID: bank}, nil
		}

		return CallbackResult{Outcome: OutcomeNotAuthorised, BankBrandID: bank}, nil
	}

	return c.connect(ctx, flow, state, result.Code)
}

// flowOf finds the open flow of the state of the response, in the session that started it, within FlowLifetime.
// It also gives the state.
func (c Consents) flowOf(ctx context.Context, session Session, response string) (Flow, string, error) {
	state, err := cdrclient.ResponseState(response)
	if err != nil {
		return Flow{}, "", fmt.Errorf("%w: %w", ErrInvalidCallback, err)
	}

	flow, found, err := c.Flows.OpenFlow(ctx, hash(state))
	if err != nil {
		return Flow{}, "", fmt.Errorf("read the flow: %w", err)
	}

	switch {
	case !found:
		return Flow{}, "", fmt.Errorf("%w: no open flow has the state", ErrInvalidCallback)
	case flow.MemberID != session.MemberID || !bytes.Equal(flow.SessionHash, hash(session.ID)):
		return Flow{}, "", fmt.Errorf("%w: a different session started the flow", ErrInvalidCallback)
	case c.Now().Sub(flow.StartedAt) > FlowLifetime:
		return Flow{}, "", fmt.Errorf("%w: the flow is older than %s", ErrInvalidCallback, FlowLifetime)
	}

	return flow, state, nil
}

// connect does not stop when the browser cancels the request, because the bank accepts the code one time only.
func (c Consents) connect(
	ctx context.Context, flow Flow, state domain.ConsentState, code string,
) (CallbackResult, error) {
	ctx = context.WithoutCancel(ctx)
	failed := CallbackResult{Outcome: OutcomeFailed, BankBrandID: state.Choices.BankBrandID}

	tokens, err := c.CDR.ExchangeCode(ctx, cdrclient.CodeExchange{
		Issuer: flow.Issuer, ClientID: flow.ClientID, RedirectURI: c.RedirectURI, Code: code,
		CodeVerifier: flow.CodeVerifier, Nonce: flow.Nonce, SharingDuration: state.Choices.SharingDuration(),
	})
	if err == nil && tokens.CDRArrangementID == "" {
		err = errors.New("the token response has no cdr_arrangement_id")
	}

	if err != nil {
		return failed, c.refuse(ctx, flow.ConsentID, domain.FlowTokenFailed)
	}

	// The token response has no expiry of the refresh token, so the end of the consent is its expiry.
	expires := c.Now().Add(state.Choices.SharingDuration())

	if err := c.Tokens.SaveTokens(ctx, flow.ConsentID, ConnectionTokens{
		CDRArrangementID: tokens.CDRArrangementID, AccessToken: tokens.AccessToken,
		AccessTokenExpiresAt: tokens.AccessTokenExpiresAt, RefreshToken: tokens.RefreshToken,
		RefreshTokenExpiresAt: expires,
	}); err != nil {
		return failed, errors.Join(fmt.Errorf("save the tokens: %w", err),
			c.refuse(ctx, flow.ConsentID, domain.FlowTokenFailed))
	}

	err = ConsentType.Execute(ctx, c.Store, flow.ConsentID, domain.GrantAuthorisation{
		CDRArrangementID: tokens.CDRArrangementID, ExpiresAt: expires,
	})
	if err != nil {
		return CallbackResult{}, fmt.Errorf("record the authorisation: %w", err)
	}

	result := CallbackResult{
		Outcome: OutcomeConnected, BankBrandID: state.Choices.BankBrandID,
		ReceiptError: c.Receipts.SendDue(ctx, flow.ConsentID),
	}

	// The new connection withdraws the connection that it replaces in the request (DR-0920, DR-1198).
	if state.Replaces != "" {
		result.Withdrawal = c.Withdrawals.WithdrawReplaced(ctx, state.Replaces, flow.ConsentID, c.Now())
	}

	return result, nil
}

func (c Consents) ConnectionsOf(ctx context.Context, memberID int64) ([]Connection, error) {
	return c.Connections.Connections(ctx, memberID, c.Now())
}

func hash(value string) []byte {
	sum := sha256.Sum256([]byte(value))

	return sum[:]
}
