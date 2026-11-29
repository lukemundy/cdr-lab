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

	// ConsentTextVersion is the version of the text of the consent page that the web app shows now. The web app keeps
	// the text of each version (services/datarecipient/design/consent.md, DR-0832).
	ConsentTextVersion = 1

	day = 24 * time.Hour
)

// The error codes of a flow with no authorisation, when the bank gives no error code.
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
	// ErrFlowEnded is a second outcome for the flow of a consent.
	ErrFlowEnded = errors.New("the authorisation flow of the consent ended")
	// ErrConsentNotEnded is an end or a deletion that the state of the consent does not permit yet, or a second one.
	ErrConsentNotEnded = errors.New("the consent has not ended, or it ended before")
)

type ConsentForm struct {
	BankBrandID       string
	Transactions      bool
	SharingPeriodDays int
	ConsentVersion    int
}

// ConsentChoices are the choices of a consent. Scopes has the scopes of the data clusters only.
type ConsentChoices struct {
	BankBrandID    string   `json:"bankBrandId"`
	Scopes         []string `json:"scopes"`
	SharingDays    int      `json:"sharingDays"`
	ConsentVersion int      `json:"consentVersion"`
}

// NewConsentChoices does not check the bank, because the list of banks is not in the domain.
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

// RequestScopes are the scopes of the request object: openid and the scopes of the data clusters.
func (c ConsentChoices) RequestScopes() []string {
	return append([]string{ScopeOpenID}, c.Scopes...)
}

// FlowErrorCode keeps an OAuth error code of the bank, and gives FlowUnknownError for a value with a different format,
// so that an event has no text from the bank.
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
	DataDeleted      bool
	Collection       CollectionState
}

type ConsentCommand interface{ isConsentCommand() }

type GiveConsent struct {
	ConsentID string
	MemberID  int64
	Choices   ConsentChoices
}

// GrantAuthorisation records the authorisation of the bank. ExpiresAt is the time of the token response and the
// sharing period.
type GrantAuthorisation struct {
	CDRArrangementID string
	ExpiresAt        time.Time
}

// RefuseAuthorisation records a flow with no authorisation. EndedAt is the time of the end of a flow that expired,
// and zero for an end at the time of the command.
type RefuseAuthorisation struct {
	ErrorCode string
	EndedAt   time.Time
}

// ExpireConsent ends an authorised consent at the end of its sharing period.
type ExpireConsent struct {
	At time.Time
}

// RecordDataDeletion records the deletion of the collected data and of the tokens of a consent that ended.
type RecordDataDeletion struct{}

func (GiveConsent) isConsentCommand()         {}
func (GrantAuthorisation) isConsentCommand()  {}
func (RefuseAuthorisation) isConsentCommand() {}
func (ExpireConsent) isConsentCommand()       {}
func (RecordDataDeletion) isConsentCommand()  {}

type ConsentEvent interface{ isConsentEvent() }

type ConsentGiven struct {
	ConsentID string `json:"consentId"`
	MemberID  int64  `json:"memberId"`
	ConsentChoices
}

type AuthorisationGranted struct {
	CDRArrangementID string    `json:"cdrArrangementId"`
	ExpiresAt        time.Time `json:"expiresAt"`
}

type AuthorisationNotGranted struct {
	ErrorCode string    `json:"errorCode"`
	EndedAt   time.Time `json:"endedAt,omitzero"`
}

// ConsentExpired has the time of the end of the sharing period, which is before the time of its record.
type ConsentExpired struct {
	ExpiredAt time.Time `json:"expiredAt"`
}

type ConsentDataDeleted struct{}

func (ConsentGiven) isConsentEvent()            {}
func (AuthorisationGranted) isConsentEvent()    {}
func (AuthorisationNotGranted) isConsentEvent() {}
func (ConsentExpired) isConsentEvent()          {}
func (ConsentDataDeleted) isConsentEvent()      {}

func HandleConsent(state ConsentState, command ConsentCommand) ([]ConsentEvent, error) {
	if c, ok := command.(GiveConsent); ok {
		if state.Given {
			return nil, ErrConsentExists
		}

		return []ConsentEvent{
			ConsentGiven{ConsentID: c.ConsentID, MemberID: c.MemberID, ConsentChoices: c.Choices},
		}, nil
	}

	if !state.Given {
		return nil, ErrConsentNotFound
	}

	switch c := command.(type) {
	case ExpireConsent:
		return handleExpiry(state, c)
	case RecordDataDeletion:
		if !state.Expired || state.DataDeleted {
			return nil, ErrConsentNotEnded
		}

		return []ConsentEvent{ConsentDataDeleted{}}, nil
	case RecordCollection, RecordCollectionFailure:
		return handleCollection(state, command)
	}

	if state.Outcome != ConsentPending {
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

// handleExpiry gives the end of the sharing period as the time of the fact.
func handleExpiry(state ConsentState, c ExpireConsent) ([]ConsentEvent, error) {
	if state.Outcome != ConsentAuthorised || state.Expired || c.At.Before(state.ExpiresAt) {
		return nil, ErrConsentNotEnded
	}

	return []ConsentEvent{ConsentExpired{ExpiredAt: state.ExpiresAt}}, nil
}

func ApplyConsent(state ConsentState, event ConsentEvent) ConsentState {
	switch e := event.(type) {
	case ConsentGiven:
		return ConsentState{Given: true, ConsentID: e.ConsentID, MemberID: e.MemberID, Choices: e.ConsentChoices}
	case AuthorisationGranted:
		state.Outcome, state.CDRArrangementID, state.ExpiresAt = ConsentAuthorised, e.CDRArrangementID, e.ExpiresAt
	case AuthorisationNotGranted:
		state.Outcome, state.ErrorCode = ConsentNotAuthorised, e.ErrorCode
	case ConsentExpired:
		state.Expired = true
	case ConsentDataDeleted:
		state.DataDeleted = true
	case CollectionSucceeded, CollectionFailed:
		state.Collection = applyCollection(state.Collection, e)
	}

	return state
}
