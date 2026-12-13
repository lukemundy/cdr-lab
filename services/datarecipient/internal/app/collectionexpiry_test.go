package app_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// useExpiresAt is the end of the sharing period of the consent that connect creates.
var useExpiresAt = startTime.Add(3*time.Minute + 90*24*time.Hour)

func (n *notificationsTest) noticeEnds(ends *memoryEnds) app.ConsentEnds {
	e := newNoticeEnds(n.consentsTest, ends, &revoker{})
	e.Receipts = n.Notifications

	return e
}

// connectAndNotice connects the consent with its receipt, and records a notice from the bank 1 day later.
func (n *notificationsTest) connectAndNotice(t *testing.T) app.ConsentEnds {
	t.Helper()

	n.connect(t)
	e := n.noticeEnds(&memoryEnds{deleteOK: true})
	n.now = startTime.Add(24 * time.Hour)

	require.NoError(t, e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1"))

	n.due.due = []string{consentID}

	return e
}

func (n *notificationsTest) sendAllDue(t *testing.T) {
	t.Helper()

	_, err := n.SendAllDue(t.Context())
	require.NoError(t, err)
}

// Verifies: DR-1274, DR-1285, DR-1288, DR-1289
func TestTheJobSendsOneCollectionExpiryNotificationAfterANoticeFromTheBank(t *testing.T) {
	n := newNotificationsTest()
	n.connectAndNotice(t)
	n.now = startTime.Add(24*time.Hour + 5*time.Minute)

	n.sendAllDue(t)
	n.sendAllDue(t)

	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent, domain.CollectionExpiryNotification},
		n.mail.kinds(), "the stream records the notification, so it does not go again")
	assert.Equal(t, memberAddress, n.mail.sent[1].to)
	assert.Equal(t, "Wattle Bank stopped sharing your data with Sorrel", n.mail.sent[1].email.Heading)
	assert.Equal(t, domain.NotificationSent{Kind: domain.CollectionExpiryNotification, SentAt: n.now},
		lastEvents(t, n.consentsTest, 1)[0])
}

// Verifies: DR-1343, DR-1249
func TestNoCollectionExpiryNotificationGoesWhenTheUseConsentExpiredBeforeTheSend(t *testing.T) {
	n := newNotificationsTest()
	n.connectAndNotice(t)
	n.now = useExpiresAt

	n.sendAllDue(t)

	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent}, n.mail.kinds())
	assert.Equal(t, 1, countOf[domain.NotificationSent](t, n.consentsTest))
}

// Verifies: DR-1343, DR-1263
func TestNoCollectionExpiryNotificationGoesWhenTheMemberWithdrewBeforeTheSend(t *testing.T) {
	n := newNotificationsTest()
	e := n.connectAndNotice(t)

	_, err := e.Withdraw(t.Context(), member, consentID)
	require.NoError(t, err)
	n.sendAllDue(t)

	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal}, n.mail.kinds())
}

// The collection consent and the use consent expire together, so a plain expiry gives no notification (DR-0834).
//
// Verifies: DR-1274, DR-1264, DR-0834
func TestAPlainExpirySendsNoCollectionExpiryNotification(t *testing.T) {
	n := newNotificationsTest()
	n.connect(t)
	n.now = useExpiresAt.Add(5 * time.Minute)

	_, err := n.noticeEnds(&memoryEnds{toEnd: []string{consentID}, deleteOK: true}).ExpireConsents(t.Context())
	require.NoError(t, err)

	n.due.due = []string{consentID}
	n.sendAllDue(t)

	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent}, n.mail.kinds())
}
