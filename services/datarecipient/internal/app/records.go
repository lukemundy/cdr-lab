package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// RecordKind is the kind of a record in the copy of the records
// (services/datarecipient/design/copy-of-the-records.md, DR-1319 to DR-1328).
type RecordKind string

const (
	RecordConsentGiven            RecordKind = "consent_given"
	RecordAuthorisationGranted    RecordKind = "authorisation_granted"
	RecordAuthorisationNotGranted RecordKind = "authorisation_not_granted"
	RecordCollectionSucceeded     RecordKind = "collection_succeeded"
	RecordCollectionFailed        RecordKind = "collection_failed"
	RecordNoticeFromBank          RecordKind = "notice_from_bank"
	RecordConsentWithdrawn        RecordKind = "consent_withdrawn"
	RecordConsentExpired          RecordKind = "consent_expired"
	RecordDataDeleted             RecordKind = "data_deleted"
	RecordNotificationSent        RecordKind = "notification_sent"
)

// EndedConsent is a consent that a withdrawal ended (DR-1325).
type EndedConsent string

const (
	CollectionConsent EndedConsent = "collection"
	UseConsent        EndedConsent = "use"
)

// CopyRecord is one event of the stream of a consent. Only the items of its kind have a value.
type CopyRecord struct {
	Kind       RecordKind
	RecordedAt time.Time
	OccurredAt time.Time

	ReplacesConsentID string
	CDRArrangementID  string
	ExpiresAt         *time.Time
	ErrorCode         string
	StartedAt         *time.Time
	Trigger           domain.CollectionTrigger
	Accounts          *int
	Transactions      *int
	Reason            domain.CollectionFailure
	DataHolderBrandID string
	Method            domain.WithdrawalMethod
	ReplacedBy        string
	Ended             []EndedConsent
	NotificationKind  domain.NotificationKind
}

// CopyConsent is a consent in the copy, with its state at the time of the copy and each record of its stream, the
// oldest first.
type CopyConsent struct {
	ConsentID        string
	Choices          domain.ConsentChoices
	CDRArrangementID string
	Status           ConsentStatus
	Records          []CopyRecord
}

// RecordsCopy is the copy of the records of a member (DR-1313). It has no member details.
type RecordsCopy struct {
	CreatedAt time.Time
	Consents  []CopyConsent
}

// Records makes the copy from the streams of the consents of the member only (DR-1332). The read model gives the
// consents of the member, their sequence and their status, as on the dashboard.
func (c Consents) Records(ctx context.Context, memberID int64) (RecordsCopy, error) {
	records, err := c.Connections.ConsentRecords(ctx, memberID)
	if err != nil {
		return RecordsCopy{}, fmt.Errorf("read the consents: %w", err)
	}

	now := c.Now()
	copied := RecordsCopy{CreatedAt: now, Consents: make([]CopyConsent, 0, len(records))}

	for _, r := range records {
		consent, err := c.copyConsent(ctx, r.ConsentID)
		if err != nil {
			return RecordsCopy{}, err
		}

		consent.Status, _ = r.StatusAt(now)
		copied.Consents = append(copied.Consents, consent)
	}

	return copied, nil
}

func (c Consents) copyConsent(ctx context.Context, consentID string) (CopyConsent, error) {
	recorded, err := c.Store.Read(ctx, ConsentType.StreamType, consentID)
	if err != nil {
		return CopyConsent{}, fmt.Errorf("read the stream of consent %s: %w", consentID, err)
	}

	state := ConsentType.Initial
	consent := CopyConsent{ConsentID: consentID, Records: make([]CopyRecord, 0, len(recorded))}

	for _, r := range recorded {
		event, err := ConsentType.Codec.Decode(r.EventData)
		if err != nil {
			return CopyConsent{}, fmt.Errorf("consent %s version %d: %w", consentID, r.StreamVersion, err)
		}

		record, err := recordOf(state, event)
		if err != nil {
			return CopyConsent{}, fmt.Errorf("consent %s version %d: %w", consentID, r.StreamVersion, err)
		}

		record.RecordedAt = r.RecordedAt
		if record.OccurredAt.IsZero() {
			record.OccurredAt = r.RecordedAt
		}

		consent.Records = append(consent.Records, record)
		state = ConsentType.Apply(state, event)
	}

	consent.Choices, consent.CDRArrangementID = state.Choices, state.CDRArrangementID

	return consent, nil
}

// recordOf gives the record of an event in the state before it. A zero OccurredAt is the time of the record
// (DR-1317). An event type that the copy does not map is an error, so that a test fails until the copy has it.
func recordOf(state domain.ConsentState, event domain.ConsentEvent) (CopyRecord, error) {
	switch e := event.(type) {
	case domain.ConsentGiven:
		return CopyRecord{Kind: RecordConsentGiven, ReplacesConsentID: e.ReplacesConsentID}, nil
	case domain.AuthorisationGranted:
		return CopyRecord{
			Kind: RecordAuthorisationGranted, CDRArrangementID: e.CDRArrangementID, ExpiresAt: new(e.ExpiresAt),
		}, nil
	case domain.AuthorisationNotGranted:
		return CopyRecord{Kind: RecordAuthorisationNotGranted, OccurredAt: e.EndedAt, ErrorCode: e.ErrorCode}, nil
	case domain.CollectionSucceeded:
		return CopyRecord{
			Kind: RecordCollectionSucceeded, OccurredAt: e.EndedAt, StartedAt: new(e.StartedAt), Trigger: e.Trigger,
			Accounts: new(e.Accounts), Transactions: new(e.Transactions),
		}, nil
	case domain.CollectionFailed:
		return CopyRecord{
			Kind: RecordCollectionFailed, OccurredAt: e.EndedAt, StartedAt: new(e.StartedAt), Trigger: e.Trigger,
			Reason: e.Reason,
		}, nil
	case domain.CollectionEndedByBank:
		return CopyRecord{
			Kind: RecordNoticeFromBank, OccurredAt: e.ReceivedAt, DataHolderBrandID: e.DataHolderBrandID,
		}, nil
	case domain.ConsentWithdrawn:
		// A notice of the bank ends the collection consent before the withdrawal (DR-1243).
		ended := []EndedConsent{CollectionConsent, UseConsent}
		if state.CollectionEnded {
			ended = []EndedConsent{UseConsent}
		}

		return CopyRecord{
			Kind: RecordConsentWithdrawn, OccurredAt: e.WithdrawnAt, Method: e.Method, ReplacedBy: e.ReplacedBy,
			Ended: ended,
		}, nil
	case domain.ConsentExpired:
		return CopyRecord{Kind: RecordConsentExpired, OccurredAt: e.ExpiredAt}, nil
	case domain.ConsentDataDeleted:
		return CopyRecord{Kind: RecordDataDeleted}, nil
	case domain.NotificationSent:
		kind, err := copyNotificationKind(e.Kind)

		return CopyRecord{Kind: RecordNotificationSent, OccurredAt: e.SentAt, NotificationKind: kind}, err
	default:
		return CopyRecord{}, fmt.Errorf("the copy of the records has no record for the event %T", event)
	}
}

// copyNotificationKind has a case for each kind, so that the exhaustive linter fails for a new kind until the copy and
// its OpenAPI schema have it (DR-1328).
func copyNotificationKind(kind domain.NotificationKind) (domain.NotificationKind, error) {
	switch kind {
	case domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal, domain.CollectionExpiryNotification,
		domain.NinetyDayNotification:
		return kind, nil
	default:
		return "", fmt.Errorf("the copy of the records has no notification kind %q", kind)
	}
}
