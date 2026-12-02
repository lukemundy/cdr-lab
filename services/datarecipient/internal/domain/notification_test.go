package domain_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var (
	agreedAt  = time.Date(2026, 11, 30, 8, 0, 0, 0, time.UTC)
	expiresAt = time.Date(2027, 2, 28, 8, 0, 0, 0, time.UTC)
)

func withdrawn(state domain.ConsentState) domain.ConsentState {
	return apply(state, []domain.ConsentEvent{domain.ConsentWithdrawn{
		Method: domain.WithdrawnOnDashboard, WithdrawnAt: time.Date(2026, 12, 1, 22, 30, 0, 0, time.UTC),
	}})
}

func sent(state domain.ConsentState, kind domain.NotificationKind) domain.ConsentState {
	return apply(state, []domain.ConsentEvent{domain.NotificationSent{Kind: kind, SentAt: agreedAt}})
}

// Verifies: DR-1261, DR-1262, DR-1263, DR-1264, DR-1265
func TestAConsentWithAnAuthorisationNeedsOneReceiptOfTheConsentAndOneOfItsWithdrawal(t *testing.T) {
	notAuthorised := apply(given(t), []domain.ConsentEvent{domain.AuthorisationNotGranted{ErrorCode: "access_denied"}})
	ended := apply(authorised(t, expiresAt), []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: bankBrandID, ReceivedAt: agreedAt},
		domain.ConsentExpired{ExpiredAt: expiresAt},
	})

	for name, tc := range map[string]struct {
		state domain.ConsentState
		want  []domain.NotificationKind
	}{
		"a pending flow":                        {given(t), nil},
		"a flow with no authorisation":          {notAuthorised, nil},
		"a withdrawal before the authorisation": {withdrawn(given(t)), nil},
		"an authorisation": {
			authorised(t, expiresAt), []domain.NotificationKind{domain.ReceiptOfConsent},
		},
		"an authorisation with its receipt": {sent(authorised(t, expiresAt), domain.ReceiptOfConsent), nil},
		"a notice and an expiry":            {sent(ended, domain.ReceiptOfConsent), nil},
		"a withdrawal": {
			sent(withdrawn(authorised(t, expiresAt)), domain.ReceiptOfConsent),
			[]domain.NotificationKind{domain.ReceiptOfWithdrawal},
		},
		"a withdrawal before the receipt of the consent": {
			withdrawn(authorised(t, expiresAt)),
			[]domain.NotificationKind{domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal},
		},
		"a withdrawal with its receipts": {
			sent(sent(withdrawn(authorised(t, expiresAt)), domain.ReceiptOfConsent), domain.ReceiptOfWithdrawal), nil,
		},
	} {
		assert.Equal(t, tc.want, tc.state.DueNotifications(), name)
	}
}

// Verifies: DR-1288, DR-1289
func TestTheStreamRecordsEachNotificationOneTime(t *testing.T) {
	state := authorised(t, expiresAt)

	events, err := domain.HandleConsent(state, domain.RecordNotification{Kind: domain.ReceiptOfConsent, At: agreedAt})
	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{domain.NotificationSent{Kind: domain.ReceiptOfConsent, SentAt: agreedAt}},
		events)

	next := apply(state, events)
	assert.Equal(t, agreedAt, next.Notified[domain.ReceiptOfConsent])
	assert.Empty(t, state.Notified, "the state before the event does not change")

	_, err = domain.HandleConsent(next, domain.RecordNotification{Kind: domain.ReceiptOfConsent, At: agreedAt})
	require.ErrorIs(t, err, domain.ErrNotificationNotDue)

	_, err = domain.HandleConsent(next, domain.RecordNotification{Kind: domain.ReceiptOfWithdrawal, At: agreedAt})
	require.ErrorIs(t, err, domain.ErrNotificationNotDue)
}

func emailContext() domain.EmailContext {
	return domain.EmailContext{
		BrandName: "Sorrel", BaseURI: "https://localhost:8585", AccreditationNumber: "ADR-000123",
		ContactAddress: "cdr@sorrel.test",
	}
}

func transactionsChoices(t *testing.T) domain.ConsentState {
	t.Helper()

	form := consentForm()
	form.Transactions = true
	choices, err := domain.NewConsentChoices(form)
	require.NoError(t, err)

	state := authorised(t, expiresAt)
	state.Choices = choices

	return state
}

// Verifies: DR-1266, DR-1267, DR-1268, DR-1269, DR-1270, DR-1271, DR-1272, DR-1273, DR-1301, DR-1341
func TestTheReceiptOfAConsentHasEachItemOfTheStandard(t *testing.T) {
	receipt := domain.NewReceipt(domain.ReceiptOfConsent, transactionsChoices(t), "Wattle Bank", agreedAt)

	email := emailContext().ReceiptEmail(receipt)

	assert.Equal(t, "Your CDR receipt from Sorrel", email.Subject)
	assert.Equal(t, "You connected Wattle Bank", email.Heading)
	assert.Equal(t, []string{
		"This is your CDR receipt. It is the record of the consent that you gave to Sorrel. Sorrel is an accredited " +
			"data recipient of the Consumer Data Right, with the accreditation number ADR-000123.",
		"Bank: Wattle Bank",
		"We use your data only to show your accounts, balances and transactions to you in Sorrel. We do not use it " +
			"for any other purpose.",
		"You agreed on 30 November 2026, 7:00 pm UTC+11. You chose to share your data for 3 months (90 days). " +
			"Your consent expires on 28 February 2027.",
		"You can withdraw your consent at any time. Select Stop sharing on the Data sharing page, or send an email " +
			"to cdr@sorrel.test. We give effect to an email within 2 business days.",
	}, email.Paragraphs)
	assert.Equal(t, []domain.List{
		{Title: "Account name, type and balance", Items: []string{
			"Name of account", "Type of account",
			"Account balance",
		}, After: 1},
		{Title: "Transaction details", Items: []string{
			"Incoming and outgoing transactions", "Amounts", "Dates",
			"Descriptions of transactions", "Who you have sent money to and received money from",
		}, After: 1},
	}, email.Lists, "each data cluster is a list of its permissions after the bank")
	assert.Equal(t, domain.Link{Text: "Review your data sharing", URL: "https://localhost:8585/data-sharing"},
		email.Button)
	assert.Equal(t, []domain.Link{{Text: "CDR policy", URL: "https://localhost:8585/cdr-policy"}}, email.Links)
}

// Verifies: DR-1266, DR-1268, DR-1269, DR-1270, DR-1272, DR-1301
func TestTheReceiptOfAWithdrawalGivesItsTimeAndTheConsentsThatItEnded(t *testing.T) {
	state := withdrawn(authorised(t, expiresAt))

	email := emailContext().ReceiptEmail(domain.NewReceipt(domain.ReceiptOfWithdrawal, state, "Wattle Bank", agreedAt))

	assert.Equal(t, "Your CDR receipt from Sorrel", email.Subject)
	assert.Equal(t, "You withdrew your consent for Wattle Bank", email.Heading)
	assert.Equal(t, "Account name, type and balance", email.Lists[0].Title)
	assert.Equal(t, "You withdrew your consent on 2 December 2026, 9:30 am UTC+11. This ended your collection "+
		"consent and your use consent.", email.Paragraphs[len(email.Paragraphs)-1],
		"no statement of a withdrawal, because no consent is current")

	state.CollectionEnded = true
	email = emailContext().ReceiptEmail(domain.NewReceipt(domain.ReceiptOfWithdrawal, state, "Wattle Bank", agreedAt))
	assert.Contains(t, email.Paragraphs[len(email.Paragraphs)-1],
		"This ended your use consent. Your collection consent ended before.")
}

// Verifies: DR-1290
func TestAReceiptHasNoIdentifierOfTheConsent(t *testing.T) {
	state := withdrawn(authorised(t, expiresAt))
	email := emailContext().ReceiptEmail(domain.NewReceipt(domain.ReceiptOfWithdrawal, state, "Wattle Bank", agreedAt))
	text := email.Subject + email.Heading + strings.Join(email.Paragraphs, "") + email.Button.URL

	for _, value := range []string{state.ConsentID, state.CDRArrangementID, strconv.FormatInt(state.MemberID, 10)} {
		assert.NotContains(t, text, value)
	}
}

// Verifies: DR-1341
func TestAnEmailTimeIsInSydneyWithItsOffsetFromUTC(t *testing.T) {
	assert.Equal(t, "30 November 2026, 7:00 pm UTC+11", domain.EmailTime(agreedAt))
	assert.Equal(t, "1 July 2026, 10:05 am UTC+10", domain.EmailTime(time.Date(2026, 7, 1, 0, 5, 0, 0, time.UTC)))
	assert.Equal(t, "28 February 2027", domain.EmailDate(expiresAt))
}

// The receipt and the copy of the records give the data and the use in the words of the consent page (DR-1267,
// DR-1269, DR-1315). The copy has consents of each version, so the Go copy of the text is the same as the text of each
// version of the web app.
//
// Verifies: DR-1267, DR-1269, DR-1315
func TestTheReceiptTextIsTheTextOfEachConsentPage(t *testing.T) {
	for version := 1; version <= domain.ConsentTextVersion; version++ {
		file := "../../../../web/apps/datarecipient-app/src/consent/v" + strconv.Itoa(version) + ".tsx"
		source, err := os.ReadFile(filepath.Clean(file))
		require.NoError(t, err)

		text := strings.Join(strings.Fields(string(source)), " ")

		for _, cluster := range []domain.DataCluster{domain.AccountCluster, domain.TransactionCluster} {
			assert.Contains(t, text, `title: "`+cluster.Title+`"`, file)
			permissions := `"` + strings.Join(cluster.Permissions, `", "`) + `"`
			assert.Contains(t, strings.ReplaceAll(text, "[ ", "["), `permissions: [`+permissions, file)
		}

		for _, days := range domain.SharingPeriodDays {
			label := `{ days: ` + strconv.Itoa(days) + `, label: "` + domain.SharingPeriodLabel(days) + `" }`
			assert.Contains(t, text, label, file)
		}

		assert.Contains(t, text, domain.UseStatement("{brand}"), file)
	}
}
