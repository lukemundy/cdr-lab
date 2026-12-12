package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/cds"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	// callsPerToken and callInterval are the DR-1013 limits: 100 calls per access token, 5 calls per second.
	callsPerToken = 100
	callInterval  = time.Second / 5
	// tokenMargin refreshes an access token that expires before a call reaches the bank.
	tokenMargin = 30 * time.Second
	// recordTimeout lets a run that used all of its job's time still record its outcome.
	recordTimeout = 10 * time.Second
)

// ErrResponseNotValid is a bank response with data that the data recipient cannot store.
var ErrResponseNotValid = errors.New("the response of the bank is not valid")

type CollectionOutcome string

const (
	CollectionSucceeded CollectionOutcome = "succeeded"
	CollectionFailed    CollectionOutcome = "failed"
	// CollectionSkipped is a run of a consent that is not a current connection, or that needs attention.
	CollectionSkipped CollectionOutcome = "skipped"
)

type CollectionRequest struct {
	ConsentID string
	Trigger   domain.CollectionTrigger
	// Full fetches the bank's default window, as the first run does, so that the run replaces all stored transactions
	// (DR-1345).
	Full bool
	// Customer is nil for an unattended run.
	Customer *cdrclient.CustomerPresent
}

type CollectionResult struct {
	Outcome CollectionOutcome
	Failure domain.CollectionFailure
}

// BankCall holds the values that every call in one run sends to the bank.
type BankCall struct {
	ResourceBaseURI string
	AuthDate        time.Time
	Customer        *cdrclient.CustomerPresent
	AccessToken     func(ctx context.Context) (string, error)
}

// BankData fetches data from the CDS resource APIs. It returns ErrResponseNotValid for data that it cannot parse.
type BankData interface {
	Accounts(ctx context.Context, call BankCall) ([]domain.Account, error)
	Balances(ctx context.Context, call BankCall) ([]domain.Balance, error)
	// Transactions fetches the bank's default window when oldest is zero.
	Transactions(ctx context.Context, call BankCall, bankAccountID string, oldest time.Time) (
		[]domain.Transaction, error)
}

type TokenRefresher interface {
	RefreshTokens(ctx context.Context, refresh cdrclient.Refresh) (cdrclient.Tokens, error)
}

type ConnectionTokenStore interface {
	Tokens(ctx context.Context, consentID string) (ConnectionTokens, error)
	UpdateAccessToken(ctx context.Context, consentID string, tokens ConnectionTokens) error
}

type SignInTimes interface {
	LastSignIn(ctx context.Context, memberID int64) (time.Time, error)
}

type CollectedDataStore interface {
	// WithReplacement returns a context in which the next append also replaces the consent's collected data.
	WithReplacement(ctx context.Context, consentID string, data domain.CollectedData) context.Context
}

// Collections runs the connections' collection runs (services/datarecipient/design/data-collection.md).
type Collections struct {
	Store         eventsourcing.Store
	Banks         OfferedBanks
	Registrations BankRegistration
	Tokens        ConnectionTokenStore
	Refresher     TokenRefresher
	SignIns       SignInTimes
	Bank          BankData
	Collected     CollectedDataStore
	Now           func() time.Time
	// Wait waits for the duration, or returns the context's error.
	Wait func(ctx context.Context, d time.Duration) error
}

// Run returns an error only when the run records no outcome, for example when the database fails.
func (c Collections) Run(ctx context.Context, req CollectionRequest) (CollectionResult, error) {
	started := c.Now()

	state, _, err := ConsentType.Load(ctx, c.Store, req.ConsentID)
	if err != nil {
		return CollectionResult{}, fmt.Errorf("load the consent: %w", err)
	}

	if !state.Collectable(started) {
		return CollectionResult{Outcome: CollectionSkipped}, nil
	}

	data, collectErr := c.collect(ctx, state, req)

	record, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()

	if collectErr != nil {
		return c.recordFailure(record, req, started, collectErr)
	}

	err = c.record(c.Collected.WithReplacement(record, req.ConsentID, data), req.ConsentID,
		domain.RecordCollection{
			StartedAt: started, EndedAt: c.Now(), Trigger: req.Trigger, Accounts: len(data.Accounts),
			Transactions: len(data.Transactions),
		})
	if errors.Is(err, domain.ErrNotCollectable) {
		return CollectionResult{Outcome: CollectionSkipped}, nil
	}

	if err != nil {
		return CollectionResult{}, fmt.Errorf("record the run: %w", err)
	}

	return CollectionResult{Outcome: CollectionSucceeded}, nil
}

func (c Collections) recordFailure(
	ctx context.Context, req CollectionRequest, started time.Time, collectErr error,
) (CollectionResult, error) {
	failure, ok := failureOf(collectErr)
	if !ok {
		return CollectionResult{}, collectErr
	}

	err := c.record(ctx, req.ConsentID, domain.RecordCollectionFailure{
		StartedAt: started, EndedAt: c.Now(), Trigger: req.Trigger, Reason: failure,
	})
	if errors.Is(err, domain.ErrNotCollectable) {
		return CollectionResult{Outcome: CollectionSkipped}, nil
	}

	if err != nil {
		return CollectionResult{}, fmt.Errorf("record the failed run: %w", err)
	}

	return CollectionResult{Outcome: CollectionFailed, Failure: failure}, nil
}

// record retries after an append from a different request, for example a withdrawal, so that the run sees the new
// state. The run's data is in the append's transaction, so a refused append stores no data
// (services/datarecipient/design/consent.md, DR-1197).
func (c Collections) record(ctx context.Context, consentID string, command domain.ConsentCommand) error {
	_, err := ConsentType.ExecuteLatest(ctx, c.Store, consentID, command)

	return err
}

func (c Collections) collect(
	ctx context.Context, state domain.ConsentState, req CollectionRequest,
) (domain.CollectedData, error) {
	bank, ok := c.Banks.Bank(state.Choices.BankBrandID)
	if !ok {
		return domain.CollectedData{}, bankError{err: ErrBankNotOffered, failure: domain.BankUnavailable}
	}

	clientID, err := c.Registrations.Ensure(ctx, bank)
	if err != nil {
		return domain.CollectedData{}, bankError{err: err}
	}

	tokens, err := c.Tokens.Tokens(ctx, req.ConsentID)
	if err != nil {
		return domain.CollectedData{}, fmt.Errorf("read the tokens: %w", err)
	}

	authDate, err := c.SignIns.LastSignIn(ctx, state.MemberID)
	if err != nil {
		return domain.CollectedData{}, fmt.Errorf("read the time of the last sign-in: %w", err)
	}

	budget := &callBudget{
		collections: c, consentID: req.ConsentID, refresh: cdrclient.Refresh{
			Issuer: bank.Issuer, ClientID: clientID, RefreshToken: tokens.RefreshToken,
		},
		tokens: tokens,
	}
	// Each run except the first starts with a refresh (DR-1009).
	if req.Trigger != domain.TriggerFirst {
		budget.tokens.AccessToken = ""
	}

	call := BankCall{
		ResourceBaseURI: bank.ResourceBaseURI, AuthDate: authDate, Customer: req.Customer,
		AccessToken: budget.accessToken,
	}

	return c.get(ctx, state, call, req.Full)
}

func (c Collections) get(
	ctx context.Context, state domain.ConsentState, call BankCall, full bool,
) (domain.CollectedData, error) {
	data := domain.CollectedData{}
	if !full {
		data.WindowStart = state.TransactionWindowStart()
	}

	var err error

	if data.Accounts, err = c.Bank.Accounts(ctx, call); err != nil {
		return domain.CollectedData{}, bankError{err: err}
	}

	if data.Balances, err = c.Bank.Balances(ctx, call); err != nil {
		return domain.CollectedData{}, bankError{err: err}
	}

	if !state.Choices.SharesTransactions() {
		return data, nil
	}

	for _, account := range data.Accounts {
		transactions, err := c.Bank.Transactions(ctx, call, account.BankAccountID, data.WindowStart)
		if err != nil {
			return domain.CollectedData{}, bankError{err: err}
		}

		for _, t := range transactions {
			// The bank can return a transaction before the window, which the run does not replace (DR-1018).
			if data.WindowStart.IsZero() || !t.EffectiveTime().Before(data.WindowStart) {
				data.Transactions = append(data.Transactions, t)
			}
		}
	}

	return data, nil
}

// callBudget returns the access token for each call, within the DR-1013 limits.
type callBudget struct {
	collections Collections
	consentID   string
	refresh     cdrclient.Refresh
	tokens      ConnectionTokens
	calls       int
	last        time.Time
}

func (b *callBudget) accessToken(ctx context.Context) (string, error) {
	c := b.collections

	if !b.last.IsZero() {
		if gap := callInterval - c.Now().Sub(b.last); gap > 0 {
			if err := c.Wait(ctx, gap); err != nil {
				return "", err
			}
		}
	}

	if b.tokens.AccessToken == "" || b.calls >= callsPerToken ||
		!c.Now().Add(tokenMargin).Before(b.tokens.AccessTokenExpiresAt) {
		if err := b.refreshToken(ctx); err != nil {
			return "", err
		}
	}

	b.calls++
	b.last = c.Now()

	return b.tokens.AccessToken, nil
}

// refreshToken saves the new tokens before using them, so that a refresh token that the bank rotates is not lost.
func (b *callBudget) refreshToken(ctx context.Context) error {
	refreshed, err := b.collections.Refresher.RefreshTokens(ctx, b.refresh)
	if err != nil {
		return bankError{err: err}
	}

	b.tokens.AccessToken, b.tokens.AccessTokenExpiresAt = refreshed.AccessToken, refreshed.AccessTokenExpiresAt
	b.tokens.RefreshToken, b.refresh.RefreshToken = refreshed.RefreshToken, refreshed.RefreshToken
	b.calls = 0

	if err := b.collections.Tokens.UpdateAccessToken(ctx, b.consentID, b.tokens); err != nil {
		return storeError{err: fmt.Errorf("save the refreshed tokens: %w", err)}
	}

	return nil
}

// bankError is an error from a call to the bank. failure is empty when failureOf derives the reason from err.
type bankError struct {
	err     error
	failure domain.CollectionFailure
}

func (e bankError) Error() string { return "the call to the bank failed: " + e.err.Error() }
func (e bankError) Unwrap() error { return e.err }

// storeError is a data recipient failure during a call to the bank, not a failure of the run.
type storeError struct{ err error }

func (e storeError) Error() string { return e.err.Error() }
func (e storeError) Unwrap() error { return e.err }

// failureOf returns false for an error that did not come from the bank, so that the run records no outcome (DR-1016).
func failureOf(err error) (domain.CollectionFailure, bool) {
	call, isBank := errors.AsType[bankError](err)
	if _, isStore := errors.AsType[storeError](err); isStore || !isBank {
		return "", false
	}

	if call.failure != "" {
		return call.failure, true
	}

	response, isResponse := errors.AsType[*cdrclient.ResponseError](err)
	_, isTransport := errors.AsType[*url.Error](err)

	revoked := isResponse && response.Status == http.StatusForbidden &&
		slices.Contains(response.Codes, cds.RevokedConsent.Code)

	switch {
	case errors.Is(err, cdrclient.ErrGrantEnded), revoked:
		return domain.ArrangementEnded, true
	case isResponse && (response.Code == "unauthorized_client" ||
		slices.Contains(response.Codes, cds.ADRStatusNotActive.Code)):
		return domain.SoftwareProductNotActive, true
	case errors.Is(err, context.Canceled):
		// A service stop is not a bank failure. The next scheduled run collects the data.
		return "", false
	case isResponse && response.Status >= http.StatusInternalServerError, isTransport,
		errors.Is(err, context.DeadlineExceeded):
		return domain.BankUnavailable, true
	default:
		return domain.ResponseNotValid, true
	}
}
