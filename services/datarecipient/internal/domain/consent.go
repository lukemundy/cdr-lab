package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
)

const (
	ScopeOpenID        = "openid"
	ScopeAccountsBasic = "bank:accounts.basic:read"
	ScopeTransactions  = "bank:transactions:read"

	// ConsentTextVersion is the version of the consent page text that the web app currently shows. The web app keeps
	// the text of each version (services/datarecipient/design/consent.md, DR-0832).
	ConsentTextVersion = 3

	day = 24 * time.Hour
)

// The error codes of a flow with no authorisation, for when the bank returns no error code.
const (
	FlowRegistrationFailed = "registration_failed"
	FlowPARFailed          = "par_failed"
	FlowTokenFailed        = "token_failed"
	FlowExpired            = "flow_expired"
	FlowUnknownError       = "unknown_error"
)

var (
	SharingPeriodDays = []int{30, 90, 180, 365}

	oauthErrorCode = regexp.MustCompile(`^[a-z_]{1,64}$`)

	ErrConsentNotFound = errors.New("the consent does not exist")
	ErrConsentExists   = errors.New("the consent exists")
	// ErrFlowEnded is a second outcome for a consent's flow.
	ErrFlowEnded = errors.New("the authorisation flow of the consent ended")
	// ErrConsentNotEnded is an end or a deletion that the consent's state does not yet permit, or a second one.
	ErrConsentNotEnded = errors.New("the consent has not ended, or it ended before")
	// ErrConsentEnded is a withdrawal of a consent that expired, that was withdrawn or that has no authorisation.
	ErrConsentEnded = errors.New("the consent ended")
	// ErrArrangementNotCurrent is a notice from a different bank, or for a consent whose collection consent is not
	// current.
	ErrArrangementNotCurrent = errors.New("the bank cannot end the arrangement of the consent")
)

// WithdrawalMethod is how the member withdrew a consent (services/datarecipient/design/consent.md, DR-1196).
type WithdrawalMethod string

const (
	WithdrawnOnDashboard   WithdrawalMethod = "dashboard"
	WithdrawnByReplacement WithdrawalMethod = "replacement"
)

type ConsentForm struct {
	BankBrandID       string
	Transactions      bool
	SharingPeriodDays int
	ConsentVersion    int
	// ReplacesConsentID is the connection that needs attention that the member is connecting again, or empty.
	ReplacesConsentID string
}

// ConsentChoices are the choices for a consent. Scopes holds only the data cluster scopes.
type ConsentChoices struct {
	BankBrandID    string   `json:"bankBrandId"`
	Scopes         []string `json:"scopes"`
	SharingDays    int      `json:"sharingDays"`
	ConsentVersion int      `json:"consentVersion"`
}

// NewConsentChoices does not check the bank, because the domain has no list of banks.
func NewConsentChoices(form ConsentForm) (ConsentChoices, error) {
	var errs []FieldError

	if !slices.Contains(SharingPeriodDays, form.SharingPeriodDays) {
		errs = append(
			errs,
			FieldError{Field: "sharingPeriodDays", Detail: "Select how long you want to share your data"},
		)
	}

	if form.ConsentVersion != ConsentTextVersion {
		errs = append(errs, FieldError{
			Field: "consentVersion", Detail: "The consent text changed. Reload the page and read it again",
		})
	}

	if len(errs) > 0 {
		return ConsentChoices{}, ValidationError{Errors: errs}
	}

	scopes := []string{ScopeAccountsBasic}
	if form.Transactions {
		scopes = append(scopes, ScopeTransactions)
	}

	return ConsentChoices{
		BankBrandID: form.BankBrandID, Scopes: scopes, SharingDays: form.SharingPeriodDays,
		ConsentVersion: form.ConsentVersion,
	}, nil
}

func (c ConsentChoices) SharingDuration() time.Duration {
	return time.Duration(c.SharingDays) * day
}

func (c ConsentChoices) SharesTransactions() bool {
	return slices.Contains(c.Scopes, ScopeTransactions)
}

// RequestScopes are the scopes of the request object: openid and the data cluster scopes.
func (c ConsentChoices) RequestScopes() []string {
	return append([]string{ScopeOpenID}, c.Scopes...)
}

// FlowErrorCode keeps the bank's OAuth error code, and returns FlowUnknownError for a value with a different format, so
// that an event holds no text from the bank.
func FlowErrorCode(bankCode string) string {
	if oauthErrorCode.MatchString(bankCode) {
		return bankCode
	}

	return FlowUnknownError
}

type ConsentOutcome string

const (
	ConsentPending       ConsentOutcome = ""
	ConsentAuthorised    ConsentOutcome = "authorised"
	ConsentNotAuthorised ConsentOutcome = "not_authorised"
)

type ConsentState struct {
	Given            bool
	ConsentID        string
	MemberID         int64
	Choices          ConsentChoices
	Outcome          ConsentOutcome
	CDRArrangementID string
	ExpiresAt        time.Time
	ErrorCode        string
	Expired          bool
	Withdrawn        bool
	WithdrawnAt      time.Time
	// CollectionEnded is true after a notice of the bank, which ends only the collection consent (DR-1243).
	CollectionEnded   bool
	CollectionEndedAt time.Time
	DataDeleted       bool
	Collection        CollectionState
	// Replaces is the consent that needs attention that this consent replaces (DR-0921).
	Replaces string
	// Notified holds the time of the last send of each notification kind (DR-1288).
	Notified map[NotificationKind]time.Time
}

type ConsentCommand interface{ isConsentCommand() }

type GiveConsent struct {
	ConsentID string
	MemberID  int64
	Choices   ConsentChoices
	Replaces  string
}

// GrantAuthorisation records the authorisation of the bank. ExpiresAt is the time of the token response and the
// sharing period.
type GrantAuthorisation struct {
	CDRArrangementID string
	ExpiresAt        time.Time
}

// RefuseAuthorisation records a flow with no authorisation. EndedAt is when a flow that expired ended, and zero for an
// end at the command's time.
type RefuseAuthorisation struct {
	ErrorCode string
	EndedAt   time.Time
}

// ExpireConsent ends an authorised consent at the end of its sharing period.
type ExpireConsent struct {
	At time.Time
}

// WithdrawConsent ends the collection consent and the use consent together.
type WithdrawConsent struct {
	Method     WithdrawalMethod
	ReplacedBy string
	// At is the request time, or the new connection's time for a replacement.
	At time.Time
}

// RecordNotice records a bank's notice at its CDR Arrangement Revocation endpoint. At is the time of receipt.
type RecordNotice struct {
	BankBrandID string
	At          time.Time
}

// RecordDataDeletion records the deletion of an ended consent's collected data and tokens.
type RecordDataDeletion struct{}

func (GiveConsent) isConsentCommand()         {}
func (GrantAuthorisation) isConsentCommand()  {}
func (RefuseAuthorisation) isConsentCommand() {}
func (ExpireConsent) isConsentCommand()       {}
func (WithdrawConsent) isConsentCommand()     {}
func (RecordNotice) isConsentCommand()        {}
func (RecordDataDeletion) isConsentCommand()  {}

type ConsentEvent interface{ isConsentEvent() }

type ConsentGiven struct {
	ConsentID string `json:"consentId"`
	MemberID  int64  `json:"memberId"`
	ConsentChoices
	ReplacesConsentID string `json:"replacesConsentId,omitempty"`
}

type AuthorisationGranted struct {
	CDRArrangementID string    `json:"cdrArrangementId"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

type AuthorisationNotGranted struct {
	ErrorCode string    `json:"errorCode"`
	EndedAt   time.Time `json:"endedAt,omitzero"`
}

// ConsentExpired carries the end time of the sharing period, which is before its record time.
type ConsentExpired struct {
	ExpiredAt time.Time `json:"expiredAt"`
}

// ConsentWithdrawn of a replacement carries the new connection's time, which can be before its record time.
type ConsentWithdrawn struct {
	Method      WithdrawalMethod `json:"method"`
	ReplacedBy  string           `json:"replacedBy,omitempty"`
	WithdrawnAt time.Time        `json:"withdrawnAt"`
}

type CollectionEndedByBank struct {
	DataHolderBrandID string    `json:"dataHolderBrandId"`
	ReceivedAt        time.Time `json:"receivedAt"`
}

type ConsentDataDeleted struct{}

func (ConsentGiven) isConsentEvent()            {}
func (AuthorisationGranted) isConsentEvent()    {}
func (AuthorisationNotGranted) isConsentEvent() {}
func (ConsentExpired) isConsentEvent()          {}
func (ConsentWithdrawn) isConsentEvent()        {}
func (CollectionEndedByBank) isConsentEvent()   {}
func (ConsentDataDeleted) isConsentEvent()      {}

func HandleConsent(state ConsentState, command ConsentCommand) ([]ConsentEvent, error) {
	if c, ok := command.(GiveConsent); ok {
		if state.Given {
			return nil, ErrConsentExists
		}

		return []ConsentEvent{ConsentGiven{
			ConsentID: c.ConsentID, MemberID: c.MemberID, ConsentChoices: c.Choices, ReplacesConsentID: c.Replaces,
		}}, nil
	}

	if !state.Given {
		return nil, ErrConsentNotFound
	}

	switch c := command.(type) {
	case ExpireConsent:
		return handleExpiry(state, c)
	case WithdrawConsent:
		if state.Outcome == ConsentNotAuthorised || state.Expired || state.Withdrawn {
			return nil, ErrConsentEnded
		}

		return []ConsentEvent{ConsentWithdrawn{Method: c.Method, ReplacedBy: c.ReplacedBy, WithdrawnAt: c.At}}, nil
	case RecordNotice:
		if !state.CollectionCurrent(c.At) || state.Choices.BankBrandID != c.BankBrandID {
			return nil, ErrArrangementNotCurrent
		}

		return []ConsentEvent{CollectionEndedByBank{DataHolderBrandID: c.BankBrandID, ReceivedAt: c.At}}, nil
	case RecordDataDeletion:
		if !state.Expired && !state.Withdrawn || state.DataDeleted {
			return nil, ErrConsentNotEnded
		}

		return []ConsentEvent{ConsentDataDeleted{}}, nil
	case RecordCollection, RecordCollectionFailure:
		return handleCollection(state, command)
	case RecordNotification:
		return handleNotification(state, c)
	}

	// A withdrawal before the authorisation ends the flow (DR-1201).
	if state.Outcome != ConsentPending || state.Withdrawn {
		return nil, ErrFlowEnded
	}

	switch c := command.(type) {
	case GrantAuthorisation:
		return []ConsentEvent{AuthorisationGranted(c)}, nil
	case RefuseAuthorisation:
		return []ConsentEvent{AuthorisationNotGranted{ErrorCode: FlowErrorCode(c.ErrorCode), EndedAt: c.EndedAt}}, nil
	default:
		return nil, fmt.Errorf("unknown consent command %T", command)
	}
}

// ReplaceableBy is true for a member's connection at the bank that needs attention (DR-0921).
func (s ConsentState) ReplaceableBy(memberID int64, bankBrandID string) bool {
	return s.Outcome == ConsentAuthorised && !s.Expired && !s.Withdrawn && !s.CollectionEnded &&
		s.Collection.NeedsAttention && s.MemberID == memberID && s.Choices.BankBrandID == bankBrandID
}

// CollectionCurrent is true for an authorised consent before its expiry time, even when it needs attention, with no
// withdrawal and no notice (DR-1231, DR-1249).
func (s ConsentState) CollectionCurrent(at time.Time) bool {
	return s.Outcome == ConsentAuthorised && at.Before(s.ExpiresAt) && !s.Expired && !s.Withdrawn &&
		!s.CollectionEnded
}

// handleExpiry sets the end of the sharing period as the fact's time.
func handleExpiry(state ConsentState, c ExpireConsent) ([]ConsentEvent, error) {
	if state.Outcome != ConsentAuthorised || state.Expired || state.Withdrawn || c.At.Before(state.ExpiresAt) {
		return nil, ErrConsentNotEnded
	}

	return []ConsentEvent{ConsentExpired{ExpiredAt: state.ExpiresAt}}, nil
}

func ApplyConsent(state ConsentState, event ConsentEvent) ConsentState {
	switch e := event.(type) {
	case ConsentGiven:
		return ConsentState{
			Given: true, ConsentID: e.ConsentID, MemberID: e.MemberID, Choices: e.ConsentChoices,
			Replaces: e.ReplacesConsentID,
		}
	case AuthorisationGranted:
		state.Outcome, state.CDRArrangementID, state.ExpiresAt = ConsentAuthorised, e.CDRArrangementID, e.ExpiresAt
	case AuthorisationNotGranted:
		state.Outcome, state.ErrorCode = ConsentNotAuthorised, e.ErrorCode
	case ConsentExpired:
		state.Expired = true
	case ConsentWithdrawn:
		state.Withdrawn, state.WithdrawnAt = true, e.WithdrawnAt
	case CollectionEndedByBank:
		state.CollectionEnded, state.CollectionEndedAt = true, e.ReceivedAt
	case ConsentDataDeleted:
		state.DataDeleted = true
	case CollectionSucceeded, CollectionFailed:
		state.Collection = applyCollection(state.Collection, e)
	case NotificationSent:
		return applyNotification(state, e)
	}

	return state
}
