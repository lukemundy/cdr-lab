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

var noticeAt = time.Date(2026, 11, 30, 22, 0, 0, 0, time.UTC)

// noticed is a consent with its receipt, whose collection consent the bank ended.
func noticed(t *testing.T) domain.ConsentState {
	t.Helper()

	return apply(sent(authorised(t, expiresAt), domain.ReceiptOfConsent), []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: noticeAt},
	})
}

// Verifies: DR-1274, DR-1288, DR-1289
func TestANoticeFromTheBankNeedsOneCollectionExpiryNotification(t *testing.T) {
	expiry := []domain.NotificationKind{domain.CollectionExpiryNotification}
	expired := apply(sent(authorised(t, expiresAt), domain.ReceiptOfConsent), []domain.ConsentEvent{
		domain.ConsentExpired{ExpiredAt: expiresAt},
	})

	for name, tc := range map[string]struct {
		state domain.ConsentState
		want  []domain.NotificationKind
	}{
		"a notice": {noticed(t), expiry},
		"a notice before the receipt of the consent": {
			apply(authorised(t, expiresAt), []domain.ConsentEvent{
				domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: noticeAt},
			}),
			[]domain.NotificationKind{domain.ReceiptOfConsent, domain.CollectionExpiryNotification},
		},
		"a notice with its notification": {sent(noticed(t), domain.CollectionExpiryNotification), nil},
		"a plain expiry":                 {expired, nil},
		"a notice and a withdrawal": {
			withdrawn(noticed(t)), []domain.NotificationKind{domain.ReceiptOfWithdrawal},
		},
	} {
		assert.Equal(t, tc.want, tc.state.DueNotifications(), name)
	}
}

// The use consent is not current from its expiry time, also before the stream records the expiry (DR-1249).
//
// Verifies: DR-1343, DR-1249
func TestNoCollectionExpiryNotificationGoesFromTheExpiryTimeOfTheUseConsent(t *testing.T) {
	state := noticed(t)

	assert.Equal(t, []domain.NotificationKind{domain.CollectionExpiryNotification},
		state.DueNotificationsAt(expiresAt.Add(-time.Second)))
	assert.Empty(t, state.DueNotificationsAt(expiresAt))

	unsent := apply(authorised(t, expiresAt), []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: noticeAt},
	})
	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent}, unsent.DueNotificationsAt(expiresAt),
		"a receipt does not depend on the time")
}

// Verifies: DR-1288
func TestTheStreamRecordsTheCollectionExpiryNotification(t *testing.T) {
	events, err := domain.HandleConsent(noticed(t),
		domain.RecordNotification{Kind: domain.CollectionExpiryNotification, At: noticeAt.Add(5 * time.Minute)})

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.NotificationSent{
		Kind: domain.CollectionExpiryNotification, SentAt: noticeAt.Add(5 * time.Minute),
	}}, events)

	_, err = domain.HandleConsent(authorised(t, expiresAt),
		domain.RecordNotification{Kind: domain.CollectionExpiryNotification, At: noticeAt})
	require.ErrorIs(t, err, domain.ErrNotificationNotDue)
}

// Verifies: DR-1275, DR-1276, DR-1277, DR-1301, DR-1341
func TestTheCollectionExpiryNotificationHasEachItemOfTheRule(t *testing.T) {
	email := emailContext().CollectionExpiryEmail(domain.NewCollectionExpiry(noticed(t), "Wattle Bank"))

	assert.Equal(t, "Sorrel no longer collects your data", email.Subject)
	assert.Equal(t, "Wattle Bank stopped sharing your data with Sorrel", email.Heading)
	assert.Equal(t, []string{
		"Wattle Bank stopped sharing your data with Sorrel on 1 December 2026, 9:00 am UTC+11. This ended your " +
			"collection consent, so Sorrel no longer collects your data from Wattle Bank.",
		"Sorrel keeps the data that it collected, to show it to you, until your use consent expires on " +
			"28 February 2027.",
		"You can withdraw your use consent at any time. Select Delete data on the Data sharing page, or send an " +
			"email to cdr@sorrel.test.",
		"After you withdraw your use consent, Sorrel deletes your data within 1 hour.",
		"Sorrel deletes all data that it no longer needs, so you do not need to ask for the deletion.",
	}, email.Paragraphs)
	assert.Equal(t, domain.Link{Text: "Review your data sharing", URL: "https://localhost:8585/data-sharing"},
		email.Button)
}

// Verifies: DR-1290
func TestTheCollectionExpiryNotificationHasNoIdentifierOfTheConsent(t *testing.T) {
	state := noticed(t)
	email := emailContext().CollectionExpiryEmail(domain.NewCollectionExpiry(state, "Wattle Bank"))
	text := email.Subject + email.Heading + strings.Join(email.Paragraphs, "") + email.Button.URL

	for _, value := range []string{state.ConsentID, state.CDRArrangementID, strconv.FormatInt(state.MemberID, 10)} {
		assert.NotContains(t, text, value)
	}
}
