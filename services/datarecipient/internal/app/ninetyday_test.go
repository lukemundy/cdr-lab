package app_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// namedRedgumBank has the name that a notification uses.
var namedRedgumBank = domain.Bank{BrandID: "redgum", Name: "Redgum Bank", Issuer: "https://redgum-bank:8281"}

// clockedEvents records each event at the time of now, as the event store records the append time.
type clockedEvents struct {
	mu      sync.Mutex
	now     *time.Time
	streams map[string][]eventsourcing.RecordedEvent
}

func (s *clockedEvents) Read(_ context.Context, streamType, streamID string) ([]eventsourcing.RecordedEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.streams[streamType+"/"+streamID]), nil
}

func (s *clockedEvents) Append(_ context.Context, appends ...eventsourcing.Append) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, a := range appends {
		key := a.StreamType + "/" + a.StreamID
		if int64(len(s.streams[key])) != a.ExpectedVersion {
			return eventsourcing.ErrVersionConflict
		}

		for _, data := range a.Events {
			s.streams[key] = append(s.streams[key], eventsourcing.RecordedEvent{
				EventData: data, StreamVersion: int64(len(s.streams[key]) + 1), RecordedAt: *s.now,
			})
		}
	}

	return nil
}

// memoryNinetyDay returns each entry of consents as a candidate, and used as the time of the member's last dashboard
// use.
type memoryNinetyDay struct {
	consents []string
	used     time.Time
	locked   bool
}

func (m *memoryNinetyDay) NinetyDayMembers(context.Context, time.Time) ([]int64, error) {
	return []int64{member}, nil
}

func (m *memoryNinetyDay) NinetyDayConsents(_ context.Context, memberID int64) ([]string, error) {
	if memberID != member {
		return nil, errors.New("no member")
	}

	return m.consents, nil
}

func (m *memoryNinetyDay) DashboardUsedAt(context.Context, int64) (time.Time, error) {
	return m.used, nil
}

func (m *memoryNinetyDay) WithMemberLock(
	ctx context.Context, _ int64, send func(ctx context.Context) error,
) (bool, error) {
	if m.locked {
		return false, nil
	}

	return true, send(ctx)
}

type ninetyDayTest struct {
	now    time.Time
	events *clockedEvents
	store  *memoryNinetyDay
	mail   *fakeNotifier
	app.Notifications
}

func newNinetyDayTest() *ninetyDayTest {
	n := &ninetyDayTest{now: startTime, store: &memoryNinetyDay{}, mail: &fakeNotifier{}}
	n.events = &clockedEvents{now: &n.now, streams: map[string][]eventsourcing.RecordedEvent{}}
	n.Notifications = app.Notifications{
		Store: n.events, NinetyDay: n.store, Members: addresses{}, Mail: n.mail,
		Brands: banksOf{consentBank, namedRedgumBank}, Accreditation: accreditation("ADR-000123"),
		Emails: domain.EmailContext{
			BrandName: "Sorrel", BaseURI: "https://localhost:8585", ContactAddress: "cdr@sorrel.test",
		},
		Now: func() time.Time { return n.now },
	}

	return n
}

func (n *ninetyDayTest) day(d int) time.Time {
	return startTime.Add(time.Duration(d) * 24 * time.Hour)
}

// connect records a consent with a sharing period of 365 days at the time of the test.
func (n *ninetyDayTest) connect(t *testing.T, consentID string, bank domain.Bank) {
	t.Helper()

	n.execute(t, consentID, domain.GiveConsent{
		ConsentID: consentID, MemberID: member, Choices: domain.ConsentChoices{
			BankBrandID: bank.BrandID, Scopes: []string{domain.ScopeAccountsBasic}, SharingDays: 365,
			ConsentVersion: 1,
		},
	})
	n.execute(t, consentID, domain.GrantAuthorisation{
		CDRArrangementID: "arrangement-" + consentID, ExpiresAt: n.now.Add(365 * 24 * time.Hour),
	})
	n.store.consents = append(n.store.consents, consentID)
}

func (n *ninetyDayTest) execute(t *testing.T, consentID string, command domain.ConsentCommand) {
	t.Helper()

	require.NoError(t, app.ConsentType.Execute(t.Context(), n.events, consentID, command))
}

func (n *ninetyDayTest) runAt(t *testing.T, at time.Time) {
	t.Helper()

	n.now = at
	_, err := n.SendNinetyDay(t.Context())
	require.NoError(t, err)
}

func (n *ninetyDayTest) notifications(t *testing.T, consentID string) []domain.NotificationSent {
	t.Helper()

	recorded, err := n.events.Read(t.Context(), app.ConsentType.StreamType, consentID)
	require.NoError(t, err)

	var sent []domain.NotificationSent

	for _, r := range recorded {
		event, err := app.ConsentType.Codec.Decode(r.EventData)
		require.NoError(t, err)

		if s, ok := event.(domain.NotificationSent); ok && s.Kind == domain.NinetyDayNotification {
			sent = append(sent, s)
		}
	}

	return sent
}

// Verifies: DR-1279, DR-1281, DR-1285, DR-1288
func TestOne90DayNotificationGoes90DaysAfterTheConsentAndNotBefore(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)

	n.runAt(t, n.day(89))
	n.runAt(t, n.day(90).Add(-time.Second))
	assert.Empty(t, n.mail.sent)

	n.runAt(t, n.day(90))
	require.Len(t, n.mail.sent, 1)
	assert.Equal(t, domain.NinetyDayNotification, n.mail.sent[0].kind)
	assert.Equal(t, memberAddress, n.mail.sent[0].to)
	assert.Equal(t, "Your data sharing with Sorrel is still on", n.mail.sent[0].email.Subject)
	assert.Contains(t, n.mail.sent[0].email.Paragraphs, "Wattle Bank: your consent is still current. Your use "+
		"consent expires on 29 November 2027.")
	assert.Equal(t, []domain.NotificationSent{{Kind: domain.NinetyDayNotification, SentAt: n.day(90)}},
		n.notifications(t, consentID))

	n.runAt(t, n.day(90).Add(5*time.Minute))
	assert.Len(t, n.mail.sent, 1, "the notification restarts the clock")
}

// Verifies: DR-1279
func TestTheNextNotificationGoes90DaysAfterTheLastOne(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.runAt(t, n.day(90))

	n.runAt(t, n.day(179))
	assert.Len(t, n.mail.sent, 1)

	n.runAt(t, n.day(180))
	assert.Len(t, n.mail.sent, 2)
}

// Verifies: DR-1278, DR-1279
func TestNoNotificationGoesWhenTheMemberViewedTheDashboardInTheLast90Days(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.store.used = n.day(10)

	n.runAt(t, n.day(90))
	n.runAt(t, n.day(99))
	assert.Empty(t, n.mail.sent)

	n.runAt(t, n.day(100))
	assert.Len(t, n.mail.sent, 1)
}

// Verifies: DR-1280
func TestACDRReceiptDoesNotRestartTheClock(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.now = n.day(30)
	n.execute(t, consentID, domain.RecordNotification{Kind: domain.ReceiptOfConsent, At: n.now})

	n.runAt(t, n.day(90))

	assert.Len(t, n.mail.sent, 1)
}

// Verifies: DR-1281, DR-1283, DR-1288
func TestOneNotificationListsEachDueConsentOfTheMemberAndEachStreamRecordsIt(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.now = n.day(1)
	n.connect(t, newConsentID, namedRedgumBank)
	n.execute(t, newConsentID, domain.RecordNotice{BankBrandID: namedRedgumBank.BrandID, At: n.now})

	n.runAt(t, n.day(91))

	require.Len(t, n.mail.sent, 1)
	paragraphs := n.mail.sent[0].email.Paragraphs
	assert.Equal(t, []string{
		"Wattle Bank: your consent is still current. Your use consent expires on 29 November 2027.",
		"Redgum Bank: your consent is still current. Your use consent expires on 30 November 2027. Redgum Bank " +
			"stopped the sharing, so Sorrel does not collect your data from Redgum Bank.",
	}, paragraphs[2:4], "in the sequence of the agreements")

	for _, id := range []string{consentID, newConsentID} {
		assert.Equal(t, []domain.NotificationSent{{Kind: domain.NinetyDayNotification, SentAt: n.day(91)}},
			n.notifications(t, id))
	}
}

// Verifies: DR-1281
func TestANotificationListsOnlyTheConsentsThatAreDue(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.now = n.day(30)
	n.connect(t, newConsentID, namedRedgumBank)

	n.runAt(t, n.day(90))

	require.Len(t, n.mail.sent, 1)
	assert.Len(t, n.mail.sent[0].email.Paragraphs, 4, "the statements and one consent")
	assert.Empty(t, n.notifications(t, newConsentID), "the clock of a consent that is not due does not restart")

	n.runAt(t, n.day(120))
	require.Len(t, n.mail.sent, 2)
	assert.Contains(t, n.mail.sent[1].email.Paragraphs[2], "Redgum Bank")
}

// Verifies: DR-1279
func TestAConsentThatIsNotCurrentGetsNoNotification(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.now = n.day(10)
	n.execute(t, consentID, domain.WithdrawConsent{Method: domain.WithdrawnOnDashboard, At: n.now})

	n.runAt(t, n.day(90))

	assert.Empty(t, n.mail.sent)
}

// Verifies: DR-1287
func TestANotificationThatDidNotGoGoesAtTheNextRun(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.mail.err = errors.New("the mail server is not available")
	n.now = n.day(90)

	_, err := n.SendNinetyDay(t.Context())

	require.ErrorIs(t, err, app.ErrMailNotSent)
	assert.Empty(t, n.notifications(t, consentID))

	n.mail.err = nil
	n.runAt(t, n.day(90).Add(5*time.Minute))
	assert.Len(t, n.mail.sent, 1)
	assert.Len(t, n.notifications(t, consentID), 1)
}

// Verifies: DR-1289
func TestAMemberWhoseLockADifferentSenderHoldsGetsNothing(t *testing.T) {
	n := newNinetyDayTest()
	n.connect(t, consentID, consentBank)
	n.store.locked = true

	n.runAt(t, n.day(90))

	assert.Empty(t, n.mail.sent)
}
