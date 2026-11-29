package domain

import (
	"errors"
	"fmt"
	"time"
)

// CollectionTrigger is what started a collection run (services/datarecipient/design/data-collection.md, DR-1015).
type CollectionTrigger string

const (
	TriggerFirst     CollectionTrigger = "first"
	TriggerScheduled CollectionTrigger = "scheduled"
	TriggerMember    CollectionTrigger = "member"
)

// CollectionFailure is the reason of a failed run (DR-1016).
type CollectionFailure string

const (
	ArrangementEnded         CollectionFailure = "arrangement_ended"
	SoftwareProductNotActive CollectionFailure = "software_product_not_active"
	BankUnavailable          CollectionFailure = "bank_unavailable"
	ResponseNotValid         CollectionFailure = "response_not_valid"
)

// TransactionOverlap is the part of the last successful run that a later run gets again (DR-1012).
const TransactionOverlap = 7 * day

// ErrNotCollectable is a run of a consent that is not a current connection, or that needs attention.
var ErrNotCollectable = errors.New("the consent has no collection")

type Account struct {
	BankAccountID   string
	DisplayName     string
	ProductCategory string
}

// Balance has amounts in the CDS AmountString format.
type Balance struct {
	BankAccountID    string
	CurrentBalance   string
	AvailableBalance string
	Currency         string
}

type Transaction struct {
	BankAccountID     string
	TransactionID     string
	Status            string
	Description       string
	Amount            string
	Currency          string
	PostingDateTime   time.Time
	ExecutionDateTime time.Time
}

// EffectiveTime is the postingDateTime, or the executionDateTime of a transaction with no postingDateTime.
func (t Transaction) EffectiveTime() time.Time {
	if !t.PostingDateTime.IsZero() {
		return t.PostingDateTime
	}

	return t.ExecutionDateTime
}

// CollectedData is the data of one successful run. WindowStart is zero for a run that got the default window of the
// bank, so that the run replaces all the stored transactions of each account.
type CollectedData struct {
	Accounts     []Account
	Balances     []Balance
	Transactions []Transaction
	WindowStart  time.Time
}

type RecordCollection struct {
	StartedAt    time.Time
	EndedAt      time.Time
	Trigger      CollectionTrigger
	Accounts     int
	Transactions int
}

type RecordCollectionFailure struct {
	StartedAt time.Time
	EndedAt   time.Time
	Trigger   CollectionTrigger
	Reason    CollectionFailure
}

func (RecordCollection) isConsentCommand()        {}
func (RecordCollectionFailure) isConsentCommand() {}

type CollectionSucceeded struct {
	StartedAt    time.Time         `json:"startedAt"`
	EndedAt      time.Time         `json:"endedAt"`
	Trigger      CollectionTrigger `json:"trigger"`
	Accounts     int               `json:"accounts"`
	Transactions int               `json:"transactions"`
}

type CollectionFailed struct {
	StartedAt time.Time         `json:"startedAt"`
	EndedAt   time.Time         `json:"endedAt"`
	Trigger   CollectionTrigger `json:"trigger"`
	Reason    CollectionFailure `json:"reason"`
}

func (CollectionSucceeded) isConsentEvent() {}
func (CollectionFailed) isConsentEvent()    {}

// CollectionState is the part of the state of a consent that the collection runs give.
type CollectionState struct {
	Runs               int
	Successes          int
	FirstSuccessEnded  time.Time
	LastSuccessStarted time.Time
	LastSuccessEnded   time.Time
	// LastRunEnded and LastRunFailed are of the last run, with either outcome.
	LastRunEnded  time.Time
	LastRunFailed bool
	// LastAttendedStarted is the start of the last run that the member was present for.
	LastAttendedStarted  time.Time
	LastScheduledStarted time.Time
	NeedsAttention       bool
}

// Collectable is true for a connection whose collection consent is current at the time and that does not need
// attention (DR-1021, DR-1025, DR-1249).
func (s ConsentState) Collectable(at time.Time) bool {
	return s.CollectionCurrent(at) && !s.Collection.NeedsAttention
}

// TransactionWindowStart is zero before the first successful run, so that the run gets the default window
// (DR-1011, DR-1012).
func (s ConsentState) TransactionWindowStart() time.Time {
	if s.Collection.LastSuccessStarted.IsZero() {
		return time.Time{}
	}

	return s.Collection.LastSuccessStarted.Add(-TransactionOverlap)
}

// handleCollection checks the end of the run, so that a run that ends after the end of the collection consent
// records no outcome and stores no data (DR-1197).
func handleCollection(state ConsentState, command ConsentCommand) ([]ConsentEvent, error) {
	var (
		event   ConsentEvent
		endedAt time.Time
	)

	switch c := command.(type) {
	case RecordCollection:
		event, endedAt = CollectionSucceeded(c), c.EndedAt
	case RecordCollectionFailure:
		event, endedAt = CollectionFailed(c), c.EndedAt
	default:
		return nil, fmt.Errorf("unknown collection command %T", command)
	}

	if !state.Collectable(endedAt) {
		return nil, ErrNotCollectable
	}

	return []ConsentEvent{event}, nil
}

func applyCollection(s CollectionState, event ConsentEvent) CollectionState {
	s.Runs++

	var (
		trigger CollectionTrigger
		started time.Time
	)

	switch e := event.(type) {
	case CollectionSucceeded:
		if s.Successes == 0 {
			s.FirstSuccessEnded = e.EndedAt
		}

		s.Successes++
		s.LastSuccessStarted, s.LastSuccessEnded = e.StartedAt, e.EndedAt
		s.LastRunEnded, s.LastRunFailed = e.EndedAt, false
		trigger, started = e.Trigger, e.StartedAt
	case CollectionFailed:
		s.NeedsAttention = s.NeedsAttention || e.Reason == ArrangementEnded
		s.LastRunEnded, s.LastRunFailed = e.EndedAt, true
		trigger, started = e.Trigger, e.StartedAt
	}

	if trigger == TriggerScheduled {
		s.LastScheduledStarted = started
	} else {
		s.LastAttendedStarted = started
	}

	return s
}
