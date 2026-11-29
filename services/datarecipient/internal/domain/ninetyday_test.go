package domain_test

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// yearExpiry is the end of a sharing period of 365 days from agreedAt.
var yearExpiry = agreedAt.Add(365 * 24 * time.Hour)

func day(n int) time.Time { return agreedAt.Add(time.Duration(n) * 24 * time.Hour) }

func notifiedAt(state domain.ConsentState, at time.Time) domain.ConsentState {
	return apply(state, []domain.ConsentEvent{domain.NotificationSent{Kind: domain.NinetyDayNotification, SentAt: at}})
}

// Verifies: DR-1279, DR-1280
func TestAConsentIsDue90DaysAfterTheLatestOfTheConsentTheDashboardAndTheNotification(t *testing.T) {
	current := sent(authorised(t, yearExpiry), domain.ReceiptOfConsent)
	ended := apply(current, []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: day(1)},
	})

	for name, tc := range map[string]struct {
		state     domain.ConsentState
		dashboard time.Time
		at        time.Time
		want      bool
	}{
		"89 days":                              {current, time.Time{}, day(89), false},
		"1 second before 90 days":              {current, time.Time{}, day(90).Add(-time.Second), false},
		"90 days":                              {current, time.Time{}, day(90), true},
		"a dashboard use in the last 90 days":  {current, day(10), day(90), false},
		"90 days after a dashboard use":        {current, day(10), day(100), true},
		"a dashboard use before the agreement": {current, day(-5), day(90), true},
		"89 days after a notification":         {notifiedAt(current, day(90)), time.Time{}, day(179), false},
		"90 days after a notification":         {notifiedAt(current, day(90)), time.Time{}, day(180), true},
		"a collection that the bank ended":     {ended, time.Time{}, day(90), true},
		"a pending flow":                       {given(t), time.Time{}, day(90), false},
		"a withdrawal":                         {withdrawn(current), time.Time{}, day(90), false},
		"an expiry":                            {authorised(t, day(90)), time.Time{}, day(90), false},
		"a recorded expiry": {
			apply(current, []domain.ConsentEvent{domain.ConsentExpired{ExpiredAt: day(80)}}), time.Time{}, day(90),
			false,
		},
	} {
		times := domain.NinetyDayTimes{AgreedAt: agreedAt, DashboardUsedAt: tc.dashboard}
		assert.Equal(t, tc.want, tc.state.NinetyDayDue(times, tc.at), name)
	}
}

// Verifies: DR-1279
func TestTheClockOfTheEventsStartsAtTheAgreementOrTheLastNotification(t *testing.T) {
	current := authorised(t, yearExpiry)

	from, ok := current.NinetyDayFrom(agreedAt)
	require.True(t, ok)
	assert.Equal(t, agreedAt, from)

	from, ok = notifiedAt(current, day(90)).NinetyDayFrom(agreedAt)
	require.True(t, ok)
	assert.Equal(t, day(90), from)

	_, ok = withdrawn(current).NinetyDayFrom(agreedAt)
	assert.False(t, ok)
}

// Verifies: DR-1288, DR-1289
func TestTheStreamRecordsA90DayNotificationOnlyWhenNoneIsInTheLast90Days(t *testing.T) {
	state := authorised(t, yearExpiry)
	record := func(s domain.ConsentState, at time.Time) error {
		_, err := domain.HandleConsent(s, domain.RecordNotification{Kind: domain.NinetyDayNotification, At: at})

		return err
	}

	events, err := domain.HandleConsent(state,
		domain.RecordNotification{Kind: domain.NinetyDayNotification, At: day(90)})
	require.NoError(t, err)
	assert.Equal(t,
		[]domain.ConsentEvent{domain.NotificationSent{Kind: domain.NinetyDayNotification, SentAt: day(90)}}, events)

	require.ErrorIs(t, record(notifiedAt(state, day(90)), day(91)), domain.ErrNotificationNotDue)
	require.NoError(t, record(notifiedAt(state, day(90)), day(180)))
	require.ErrorIs(t, record(withdrawn(state), day(90)), domain.ErrNotificationNotDue)
	require.ErrorIs(t, record(state, yearExpiry), domain.ErrNotificationNotDue)
}

// Verifies: DR-1282, DR-1283, DR-1284, DR-1290, DR-1296, DR-1301, DR-1341
func TestThe90DayNotificationListsEachDueConsent(t *testing.T) {
	email := emailContext().NinetyDayEmail([]domain.NinetyDayItem{
		{BankName: "Wattle Bank", ExpiresAt: yearExpiry},
		{BankName: "Redgum Bank", ExpiresAt: expiresAt, CollectionEnded: true},
	})

	assert.Equal(t, "Your data sharing with Sorrel is still on", email.Subject)
	assert.Equal(t, "Your data sharing is still on", email.Heading)
	assert.Equal(t, []string{
		"Your consent to share your data with Sorrel is still current. Sorrel is an accredited data recipient of " +
			"the Consumer Data Right, with the accreditation number ADR-000123.",
		"We use your data only to show your accounts, balances and transactions to you in Sorrel. We do not use it " +
			"for any other purpose.",
		"Wattle Bank: your consent is still current. Your use consent expires on 30 November 2027.",
		"Redgum Bank: your consent is still current. Your use consent expires on 28 February 2027. Redgum Bank " +
			"stopped the sharing, so Sorrel does not collect your data from Redgum Bank.",
		"You can review and withdraw each consent at any time on the Data sharing page.",
	}, email.Paragraphs)
	assert.Equal(t, domain.Link{Text: "Review your data sharing", URL: "https://localhost:8585/data-sharing"},
		email.Button)
	assert.Empty(t, email.Links)
}

// Verifies: DR-1290
func TestA90DayNotificationHasNoIdentifierOfTheConsent(t *testing.T) {
	state := authorised(t, yearExpiry)
	email := emailContext().NinetyDayEmail([]domain.NinetyDayItem{domain.NewNinetyDayItem(state, "Wattle Bank")})
	text := email.Subject + email.Heading + strings.Join(email.Paragraphs, "") + email.Button.URL

	for _, value := range []string{state.ConsentID, state.CDRArrangementID, strconv.FormatInt(state.MemberID, 10)} {
		assert.NotContains(t, text, value)
	}
}
