package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const memberAddress = "member@example.test"

// Brand gives each bank of the list, as the copy of the Register gives a brand in each status.
func (b banksOf) Brand(brandID string) (domain.Bank, bool) { return b.Bank(brandID) }

type sentNotification struct {
	kind  domain.NotificationKind
	to    string
	email domain.Email
}

type fakeNotifier struct {
	sent []sentNotification
	err  error
}

func (f *fakeNotifier) SendNotification(
	_ context.Context, kind domain.NotificationKind, to string, email domain.Email,
) error {
	if f.err != nil {
		return f.err
	}

	f.sent = append(f.sent, sentNotification{kind: kind, to: to, email: email})

	return nil
}

func (f *fakeNotifier) kinds() []domain.NotificationKind {
	var kinds []domain.NotificationKind
	for _, s := range f.sent {
		kinds = append(kinds, s.kind)
	}

	return kinds
}

// memoryDue gives the consents of due, and holds the lock of each consent in locked.
type memoryDue struct {
	due    []string
	locked map[string]bool
}

func (m *memoryDue) ConsentsWithDueNotifications(context.Context) ([]string, error) {
	return m.due, nil
}

func (m *memoryDue) WithConsentLock(
	ctx context.Context, consentID string, send func(ctx context.Context) error,
) (bool, error) {
	if m.locked[consentID] {
		return false, nil
	}

	return true, send(ctx)
}

type addresses struct{}

func (addresses) MemberEmail(_ context.Context, memberID int64) (domain.EmailAddress, error) {
	if memberID != member {
		return domain.EmailAddress{}, errors.New("no member")
	}

	return domain.ParseEmailAddress(memberAddress)
}

type accreditation string

func (a accreditation) AccreditationNumber() string { return string(a) }

type notificationsTest struct {
	*consentsTest

	mail *fakeNotifier
	due  *memoryDue
	ends app.ConsentEnds
	app.Notifications
}

// newNotificationsTest connects the callback and the withdrawals to the notifications.
func newNotificationsTest() *notificationsTest {
	c := newConsentsTest()
	n := &notificationsTest{consentsTest: c, mail: &fakeNotifier{}, due: &memoryDue{locked: map[string]bool{}}}
	n.Notifications = app.Notifications{
		Store: c.events, Due: n.due, Members: addresses{}, Mail: n.mail, Brands: banksOf{consentBank},
		Accreditation: accreditation("ADR-000123"), Now: func() time.Time { return c.now },
		Emails: domain.EmailContext{
			BrandName: "Sorrel", BaseURI: "https://localhost:8585", ContactAddress: "cdr@sorrel.test",
		},
	}
	c.consents.Receipts = n.Notifications
	n.ends = newWithdrawalEnds(c, &memoryEnds{deleteOK: true}, &revoker{})
	n.ends.Receipts = n.Notifications
	c.consents.Withdrawals = n.ends

	return n
}

func (n *notificationsTest) connect(t *testing.T) app.CallbackResult {
	t.Helper()

	n.start(t)
	n.now = startTime.Add(3 * time.Minute)

	result, err := n.consents.Complete(t.Context(), session, response(t, flowState))
	require.NoError(t, err)

	return result
}

// Verifies: DR-1261, DR-1265, DR-1285, DR-1286, DR-1288, DR-0831
func TestTheCallbackOfAnAuthorisationSendsOneReceiptAndRecordsIt(t *testing.T) {
	n := newNotificationsTest()

	result := n.connect(t)

	require.NoError(t, result.ReceiptError)
	require.Len(t, n.mail.sent, 1)
	assert.Equal(t, domain.ReceiptOfConsent, n.mail.sent[0].kind)
	assert.Equal(t, memberAddress, n.mail.sent[0].to)
	assert.Equal(t, "You connected Wattle Bank", n.mail.sent[0].email.Heading)
	assert.Equal(
		t,
		domain.NotificationSent{Kind: domain.ReceiptOfConsent, SentAt: n.now},
		lastEvents(t, n.consentsTest, 1)[0],
	)
}

// Verifies: DR-1262
func TestAFlowWithNoAuthorisationSendsNoReceipt(t *testing.T) {
	n := newNotificationsTest()
	n.bank.response.Code, n.bank.response.Error = "", "access_denied"

	n.connect(t)
	require.NoError(t, n.SendDue(t.Context(), consentID))

	assert.Empty(t, n.mail.sent)
}

// Verifies: DR-1286, DR-1287, DR-1289
func TestAReceiptThatDidNotGoInTheRequestGoesOneTimeFromTheJob(t *testing.T) {
	n := newNotificationsTest()
	n.mail.err = errors.New("the mail server is not available")

	result := n.connect(t)

	assert.Equal(t, app.OutcomeConnected, result.Outcome, "the response does not change")
	require.ErrorIs(t, result.ReceiptError, app.ErrMailNotSent)
	assert.Zero(t, countOf[domain.NotificationSent](t, n.consentsTest))

	n.mail.err = nil
	n.due.due = []string{consentID}
	n.now = startTime.Add(8 * time.Minute)

	count, err := n.SendAllDue(t.Context())
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent}, n.mail.kinds())
	assert.Equal(
		t,
		domain.NotificationSent{Kind: domain.ReceiptOfConsent, SentAt: n.now},
		lastEvents(t, n.consentsTest, 1)[0],
	)

	_, err = n.SendAllDue(t.Context())
	require.NoError(t, err)
	assert.Len(t, n.mail.sent, 1, "the stream records the receipt, so it does not go again")
}

// Verifies: DR-1289
func TestAConsentWhoseLockADifferentSenderHoldsSendsNothing(t *testing.T) {
	n := newNotificationsTest()
	n.due.locked[consentID] = true

	result := n.connect(t)

	require.NoError(t, result.ReceiptError)
	assert.Empty(t, n.mail.sent)
}

// Verifies: DR-1263, DR-1270, DR-1288
func TestAWithdrawalSendsTheReceiptOfTheWithdrawal(t *testing.T) {
	n := newNotificationsTest()
	n.connect(t)
	n.now = startTime.Add(time.Hour)

	result, err := n.ends.Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	require.NoError(t, result.ReceiptError)
	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal}, n.mail.kinds())
	assert.Equal(t, "You withdrew your consent for Wattle Bank", n.mail.sent[1].email.Heading)
	assert.Equal(t, domain.NotificationSent{Kind: domain.ReceiptOfWithdrawal, SentAt: n.now},
		lastEvents(t, n.consentsTest, 1)[0])
}

// Verifies: DR-1263, DR-1286
func TestAWithdrawalWhoseReceiptFailsCompletesAndTheJobSendsBothReceipts(t *testing.T) {
	n := newNotificationsTest()
	n.mail.err = errors.New("the mail server is not available")
	n.connect(t)

	result, err := n.ends.Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	require.ErrorIs(t, result.ReceiptError, app.ErrMailNotSent)
	assert.IsType(t, domain.ConsentDataDeleted{}, lastEvents(t, n.consentsTest, 1)[0])

	n.mail.err = nil
	n.due.due = []string{consentID}
	_, err = n.SendAllDue(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []domain.NotificationKind{domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal}, n.mail.kinds())
}

// Verifies: DR-1262
func TestAWithdrawalBeforeTheAuthorisationSendsNoReceipt(t *testing.T) {
	n := newNotificationsTest()
	n.start(t)

	result, err := n.ends.Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	require.NoError(t, result.ReceiptError)
	assert.Empty(t, n.mail.sent)
}

// Verifies: DR-1263
func TestTheCallbackOfAReplacementSendsTheReceiptOfTheNewConsentAndOfTheWithdrawal(t *testing.T) {
	n := newNotificationsTest()
	n.connect(t)
	attention(t, n.consentsTest)

	replaces := form()
	replaces.ReplacesConsentID = consentID
	n.consents.NewID = func() string { return newConsentID }
	_, err := n.consents.Give(t.Context(), member, customer, replaces)
	require.NoError(t, err)
	_, err = n.consents.Start(t.Context(), session, newConsentID)
	require.NoError(t, err)

	result, err := n.consents.Complete(t.Context(), session, response(t, flowState))

	require.NoError(t, err)
	require.NoError(t, result.ReceiptError)
	require.NoError(t, result.Withdrawal.ReceiptError)
	assert.Equal(t, []domain.NotificationKind{
		domain.ReceiptOfConsent, domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal,
	}, n.mail.kinds())
}
