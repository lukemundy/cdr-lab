package app_test

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var copyTime = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

// stream records the events of the consent in the memory store, each at its time of record.
type stream struct {
	t      *testing.T
	events *memoryEvents
	id     string
}

func (s stream) add(at time.Time, events ...domain.ConsentEvent) {
	s.t.Helper()

	data, err := app.ConsentType.Encode(events)
	require.NoError(s.t, err)

	key := app.ConsentType.StreamType + "/" + s.id
	for _, d := range data {
		s.events.streams[key] = append(s.events.streams[key], eventsourcing.RecordedEvent{
			EventData: d, StreamVersion: int64(len(s.events.streams[key]) + 1), RecordedAt: at,
		})
	}
}

type recordsTest struct {
	consents app.Consents
	events   *memoryEvents
	data     *collectedData
}

func newRecordsTest() *recordsTest {
	r := &recordsTest{
		events: &memoryEvents{streams: map[string][]eventsourcing.RecordedEvent{}},
		data:   newCollectedData(),
	}
	r.consents = app.Consents{Store: r.events, Connections: r.data, Now: func() time.Time { return copyTime }}

	return r
}

func (r *recordsTest) stream(t *testing.T, id string) stream {
	return stream{t: t, events: r.events, id: id}
}

var copyChoices = domain.ConsentChoices{
	BankBrandID: "wattle", Scopes: []string{domain.ScopeAccountsBasic, domain.ScopeTransactions}, SharingDays: 90,
	ConsentVersion: domain.ConsentTextVersion,
}

// fullHistory records a consent with each kind of record up to the withdrawal, and gives the time of each record.
func fullHistory(t *testing.T, s stream) []time.Time {
	t.Helper()

	at := []time.Time{startTime}
	for i := 1; i < 7; i++ {
		at = append(at, startTime.Add(time.Duration(i)*time.Hour))
	}

	s.add(at[0], domain.ConsentGiven{ConsentID: s.id, MemberID: member, ConsentChoices: copyChoices})
	s.add(at[1], domain.AuthorisationGranted{CDRArrangementID: "arrangement-1", ExpiresAt: startTime.Add(90 * day)},
		domain.NotificationSent{Kind: domain.ReceiptOfConsent, SentAt: at[1].Add(-time.Second)})
	s.add(at[2], domain.CollectionSucceeded{
		StartedAt: at[2].Add(-3 * time.Second), EndedAt: at[2].Add(-time.Second), Trigger: domain.TriggerFirst,
		Accounts: 3, Transactions: 0,
	})
	s.add(at[3], domain.CollectionFailed{
		StartedAt: at[3].Add(-2 * time.Second), EndedAt: at[3].Add(-time.Second), Trigger: domain.TriggerScheduled,
		Reason: domain.BankUnavailable,
	})
	s.add(at[4], domain.CollectionEndedByBank{DataHolderBrandID: "wattle", ReceivedAt: at[4].Add(-time.Second)})
	s.add(at[5], domain.ConsentWithdrawn{Method: domain.WithdrawnOnDashboard, WithdrawnAt: at[5].Add(-time.Second)},
		domain.NotificationSent{Kind: domain.ReceiptOfWithdrawal, SentAt: at[5]})

	return at
}

const day = 24 * time.Hour

// The copy after the deletion has each record of the copy before it, and the record of the deletion.
//
// Verifies: DR-1305, DR-1314, DR-1315, DR-1316, DR-1317, DR-1319, DR-1320, DR-1322, DR-1323, DR-1324, DR-1325
// Verifies: DR-1327, DR-1328, DR-1332, DR-1338
func TestTheCopyKeepsEachRecordOfAConsentAfterTheDeletionOfItsData(t *testing.T) {
	r := newRecordsTest()
	r.data.records = []app.ConsentRecord{{
		ConsentID: consentID, GivenAt: startTime, WithdrawnAt: new(startTime.Add(5 * time.Hour)),
	}}
	s := r.stream(t, consentID)
	at := fullHistory(t, s)

	before, err := r.consents.Records(t.Context(), member)
	require.NoError(t, err)

	s.add(at[6], domain.ConsentDataDeleted{})

	after, err := r.consents.Records(t.Context(), member)
	require.NoError(t, err)

	assert.Equal(t, copyTime, after.CreatedAt)
	require.Len(t, after.Consents, 1)
	consent := after.Consents[0]
	assert.Equal(t, consentID, consent.ConsentID)
	assert.Equal(t, copyChoices, consent.Choices)
	assert.Equal(t, "arrangement-1", consent.CDRArrangementID)
	assert.Equal(t, app.StatusWithdrawn, consent.Status)

	assert.Equal(t, []app.CopyRecord{
		{Kind: app.RecordConsentGiven, RecordedAt: at[0], OccurredAt: at[0]},
		{
			Kind: app.RecordAuthorisationGranted, RecordedAt: at[1], OccurredAt: at[1],
			CDRArrangementID: "arrangement-1", ExpiresAt: new(startTime.Add(90 * day)),
		},
		{
			Kind: app.RecordNotificationSent, RecordedAt: at[1], OccurredAt: at[1].Add(-time.Second),
			NotificationKind: domain.ReceiptOfConsent,
		},
		{
			Kind: app.RecordCollectionSucceeded, RecordedAt: at[2], OccurredAt: at[2].Add(-time.Second),
			StartedAt: new(at[2].Add(-3 * time.Second)), Trigger: domain.TriggerFirst, Accounts: new(3),
			Transactions: new(0),
		},
		{
			Kind: app.RecordCollectionFailed, RecordedAt: at[3], OccurredAt: at[3].Add(-time.Second),
			StartedAt: new(at[3].Add(-2 * time.Second)), Trigger: domain.TriggerScheduled,
			Reason: domain.BankUnavailable,
		},
		{
			Kind: app.RecordNoticeFromBank, RecordedAt: at[4], OccurredAt: at[4].Add(-time.Second),
			DataHolderBrandID: "wattle",
		},
		{
			Kind: app.RecordConsentWithdrawn, RecordedAt: at[5], OccurredAt: at[5].Add(-time.Second),
			Method: domain.WithdrawnOnDashboard, Ended: []app.EndedConsent{app.UseConsent},
		},
		{
			Kind: app.RecordNotificationSent, RecordedAt: at[5], OccurredAt: at[5],
			NotificationKind: domain.ReceiptOfWithdrawal,
		},
		{Kind: app.RecordDataDeleted, RecordedAt: at[6], OccurredAt: at[6]},
	}, consent.Records)

	before.Consents[0].Records = append(before.Consents[0].Records, consent.Records[len(consent.Records)-1])
	assert.Equal(t, before, after)
	assert.Empty(t, r.data.reads, "the copy reads no collected data")
}

// Verifies: DR-1321, DR-1325, DR-1326, DR-1319
func TestTheCopyGivesTheItemsOfEachKindOfEnd(t *testing.T) {
	r := newRecordsTest()
	replacement, expired, refused := "c-replacement", "c-expired", "c-refused"
	r.data.records = []app.ConsentRecord{
		{ConsentID: replacement, GivenAt: startTime.Add(time.Hour)},
		{ConsentID: expired, GivenAt: startTime},
		{ConsentID: refused, GivenAt: startTime},
	}

	r.stream(t, replacement).add(startTime.Add(time.Hour), domain.ConsentGiven{
		ConsentID: replacement, MemberID: member, ConsentChoices: copyChoices, ReplacesConsentID: expired,
	})

	s := r.stream(t, expired)
	s.add(startTime, domain.ConsentGiven{ConsentID: expired, MemberID: member, ConsentChoices: copyChoices})
	s.add(startTime.Add(time.Minute), domain.ConsentWithdrawn{
		Method: domain.WithdrawnByReplacement, ReplacedBy: replacement, WithdrawnAt: startTime,
	})

	flowEnd := startTime.Add(30 * time.Minute)
	f := r.stream(t, refused)
	f.add(startTime, domain.ConsentGiven{ConsentID: refused, MemberID: member, ConsentChoices: copyChoices})
	f.add(flowEnd.Add(time.Minute), domain.AuthorisationNotGranted{ErrorCode: "access_denied", EndedAt: flowEnd})

	e := r.stream(t, "c-ended")
	r.data.records = append(r.data.records, app.ConsentRecord{ConsentID: "c-ended", GivenAt: startTime})
	e.add(startTime, domain.ConsentGiven{ConsentID: "c-ended", MemberID: member, ConsentChoices: copyChoices})
	e.add(startTime.Add(90*day+time.Minute), domain.ConsentExpired{ExpiredAt: startTime.Add(90 * day)})

	copied, err := r.consents.Records(t.Context(), member)
	require.NoError(t, err)
	require.Len(t, copied.Consents, 4)

	assert.Equal(t, expired, copied.Consents[0].Records[0].ReplacesConsentID)
	assert.Equal(t, app.CopyRecord{
		Kind: app.RecordConsentWithdrawn, RecordedAt: startTime.Add(time.Minute), OccurredAt: startTime,
		Method: domain.WithdrawnByReplacement, ReplacedBy: replacement,
		Ended: []app.EndedConsent{app.CollectionConsent, app.UseConsent},
	}, copied.Consents[1].Records[1])
	assert.Equal(t, app.CopyRecord{
		Kind: app.RecordAuthorisationNotGranted, RecordedAt: flowEnd.Add(time.Minute), OccurredAt: flowEnd,
		ErrorCode: "access_denied",
	}, copied.Consents[2].Records[1])
	assert.Equal(t, app.CopyRecord{
		Kind: app.RecordConsentExpired, RecordedAt: startTime.Add(90*day + time.Minute),
		OccurredAt: startTime.Add(90 * day),
	}, copied.Consents[3].Records[1])
}

// The event golden file has a sample of each registered event type, so a new event type fails here until the copy
// has a record for it.
//
// Verifies: DR-1316
func TestTheCopyHasARecordForEachEventType(t *testing.T) {
	file, err := os.ReadFile("testdata/events.golden.json")
	require.NoError(t, err)

	var golden map[string]struct {
		SchemaVersion int             `json:"schemaVersion"`
		Payload       json.RawMessage `json:"payload"`
	}
	require.NoError(t, json.Unmarshal(file, &golden))
	require.NotEmpty(t, golden)

	for key, entry := range golden {
		eventType, ok := strings.CutPrefix(key, app.ConsentType.StreamType+"/")
		if !ok {
			continue
		}

		t.Run(eventType, func(t *testing.T) {
			r := newRecordsTest()
			r.data.records = []app.ConsentRecord{{ConsentID: consentID, GivenAt: startTime}}
			s := r.stream(t, consentID)
			s.add(startTime, domain.ConsentGiven{ConsentID: consentID, MemberID: member, ConsentChoices: copyChoices})

			key := app.ConsentType.StreamType + "/" + consentID
			r.events.streams[key] = append(r.events.streams[key], eventsourcing.RecordedEvent{
				EventType: eventType, SchemaVersion: entry.SchemaVersion, Payload: entry.Payload,
				StreamVersion: 2, RecordedAt: startTime.Add(time.Hour),
			})

			copied, err := r.consents.Records(t.Context(), member)
			require.NoError(t, err)
			require.Len(t, copied.Consents[0].Records, 2)
			assert.NotEmpty(t, copied.Consents[0].Records[1].Kind)
		})
	}
}

func TestTheCopyGivesTheErrorOfTheStores(t *testing.T) {
	r := newRecordsTest()
	r.data.err = errors.New("down")

	_, err := r.consents.Records(t.Context(), member)
	require.ErrorIs(t, err, r.data.err)

	r = newRecordsTest()
	r.data.records = []app.ConsentRecord{{ConsentID: consentID, GivenAt: startTime}}
	r.stream(t, consentID).add(startTime, domain.ConsentGiven{ConsentID: consentID, MemberID: member})
	key := app.ConsentType.StreamType + "/" + consentID
	r.events.streams[key][0].EventType = "Unknown"

	_, err = r.consents.Records(t.Context(), member)
	require.Error(t, err)
}

// Verifies: DR-1307
func TestTheCopyHasOnlyTheConsentsOfTheMember(t *testing.T) {
	r := newRecordsTest()
	r.data.records = []app.ConsentRecord{{ConsentID: consentID, GivenAt: startTime}}
	r.stream(t, consentID).add(startTime, domain.ConsentGiven{ConsentID: consentID, MemberID: member})

	copied, err := r.consents.Records(t.Context(), member+1)
	require.NoError(t, err)
	assert.Empty(t, copied.Consents)
}

// The copy gives each notification kind of its OpenAPI schema, and a kind that the copy does not have is an error. The
// exhaustive linter fails for a new kind until the copy has it.
//
// Verifies: DR-1309, DR-1328
func TestTheCopyHasEachNotificationKindOfItsSchema(t *testing.T) {
	document, err := os.ReadFile("../adapter/webapp/openapi.yaml")
	require.NoError(t, err)

	enum := regexp.MustCompile(`(?s)NotificationSentRecord:.*?notificationKind:\s+type: string\s+enum: \[([^\]]+)\]`).
		FindSubmatch(document)
	require.NotNil(t, enum)

	var kinds []domain.NotificationKind
	for kind := range strings.SplitSeq(string(enum[1]), ",") {
		kinds = append(kinds, domain.NotificationKind(strings.TrimSpace(kind)))
	}

	assert.ElementsMatch(t, []domain.NotificationKind{
		domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal, domain.CollectionExpiryNotification,
		domain.NinetyDayNotification,
	}, kinds)

	for _, kind := range kinds {
		copied, err := copyWithNotification(t, kind)

		require.NoError(t, err, kind)
		assert.Equal(t, kind, copied.Consents[0].Records[1].NotificationKind)
	}

	_, err = copyWithNotification(t, "unknown")
	require.Error(t, err)
}

func copyWithNotification(t *testing.T, kind domain.NotificationKind) (app.RecordsCopy, error) {
	t.Helper()

	r := newRecordsTest()
	r.data.records = []app.ConsentRecord{{ConsentID: consentID, GivenAt: startTime}}
	r.stream(t, consentID).add(startTime,
		domain.ConsentGiven{ConsentID: consentID, MemberID: member, ConsentChoices: copyChoices},
		domain.NotificationSent{Kind: kind, SentAt: startTime})

	return r.consents.Records(t.Context(), member)
}
