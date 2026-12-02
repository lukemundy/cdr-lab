package domain

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

// NotificationKind is the kind of an email of the notifications area (services/datarecipient/design/notifications.md,
// DR-1288). The value is also the kind in telemetry (DR-1300).
type NotificationKind string

const (
	ReceiptOfConsent    NotificationKind = "receipt_consent"
	ReceiptOfWithdrawal NotificationKind = "receipt_withdrawal"
	// CollectionExpiryNotification tells the member that the collection consent ended while the use consent is
	// current (DR-1274).
	CollectionExpiryNotification NotificationKind = "collection_expiry"
	// NinetyDayNotification says that a consent is still current (DR-1278 to DR-1284).
	NinetyDayNotification NotificationKind = "ninety_day"
)

// ErrNotificationNotDue is a record of a notification that the consent does not need, or a second record of one.
var ErrNotificationNotDue = errors.New("the consent does not need the notification")

// RecordNotification has the time of the send in At.
type RecordNotification struct {
	Kind NotificationKind
	At   time.Time
}

type NotificationSent struct {
	Kind   NotificationKind `json:"kind"`
	SentAt time.Time        `json:"sentAt"`
}

func (RecordNotification) isConsentCommand() {}
func (NotificationSent) isConsentEvent()     {}

// DueNotifications gives the notifications that the consent needs and that the stream does not record, in the
// sequence of their send. Only a consent with an authorisation gets a CDR receipt (DR-1261 to DR-1264). The result
// does not depend on the time, so the read model can keep it; DueNotificationsAt gives the notifications to send.
func (s ConsentState) DueNotifications() []NotificationKind {
	if s.Outcome != ConsentAuthorised {
		return nil
	}

	var due []NotificationKind

	if _, sent := s.Notified[ReceiptOfConsent]; !sent {
		due = append(due, ReceiptOfConsent)
	}

	// Only a notice from the bank ends the collection consent before the use consent (DR-0834, DR-1243).
	if _, sent := s.Notified[CollectionExpiryNotification]; s.CollectionEnded && !s.Expired && !s.Withdrawn && !sent {
		due = append(due, CollectionExpiryNotification)
	}

	if _, sent := s.Notified[ReceiptOfWithdrawal]; s.Withdrawn && !sent {
		due = append(due, ReceiptOfWithdrawal)
	}

	return due
}

func handleNotification(state ConsentState, c RecordNotification) ([]ConsentEvent, error) {
	if c.Kind == NinetyDayNotification {
		return handleNinetyDay(state, c)
	}

	if !slices.Contains(state.DueNotifications(), c.Kind) {
		return nil, ErrNotificationNotDue
	}

	return []ConsentEvent{NotificationSent{Kind: c.Kind, SentAt: c.At}}, nil
}

// applyNotification copies the map, so that a state that a caller keeps does not change.
func applyNotification(state ConsentState, e NotificationSent) ConsentState {
	notified := maps.Clone(state.Notified)
	if notified == nil {
		notified = map[NotificationKind]time.Time{}
	}

	notified[e.Kind] = e.SentAt
	state.Notified = notified

	return state
}

// DataCluster is a data cluster in the data language of the CDS (DR-0806). The text is the same as on the newest
// consent page of the web app (web/apps/datarecipient-app/src/consent), and a test compares them.
type DataCluster struct {
	Title       string
	Permissions []string
}

var (
	AccountCluster = DataCluster{
		Title:       "Account name, type and balance",
		Permissions: []string{"Name of account", "Type of account", "Account balance"},
	}
	TransactionCluster = DataCluster{
		Title: "Transaction details",
		Permissions: []string{
			"Incoming and outgoing transactions", "Amounts", "Dates", "Descriptions of transactions",
			"Who you have sent money to and received money from",
		},
	}

	sharingPeriodLabels = map[int]string{
		30: "1 month (30 days)", 90: "3 months (90 days)", 180: "6 months (180 days)", 365: "12 months (365 days)",
	}
)

func (c ConsentChoices) DataClusters() []DataCluster {
	clusters := []DataCluster{AccountCluster}
	if c.SharesTransactions() {
		clusters = append(clusters, TransactionCluster)
	}

	return clusters
}

// SharingPeriodLabel is the label of the sharing period on the consent page.
func SharingPeriodLabel(days int) string {
	if label, ok := sharingPeriodLabels[days]; ok {
		return label
	}

	return fmt.Sprintf("%d days", days)
}

// UseStatement is the use of the data on the consent page (DR-0810).
func UseStatement(brand string) string {
	return "We use your data only to show your accounts, balances and transactions to you in " + brand +
		". We do not use it for any other purpose."
}

// Receipt has the facts of a CDR receipt (DR-1266 to DR-1273). It has no ID and no data of the member (DR-1290).
type Receipt struct {
	Kind     NotificationKind
	BankName string
	Choices  ConsentChoices
	AgreedAt time.Time
	// ExpiresAt is the end of the sharing period, from the authorisation.
	ExpiresAt   time.Time
	WithdrawnAt time.Time
	// UseOnly is a withdrawal that ended the use consent only, after the bank ended the collection consent.
	UseOnly bool
}

// NewReceipt gives the receipt of the kind for the consent. agreedAt is the time of the record of the consent.
func NewReceipt(kind NotificationKind, state ConsentState, bankName string, agreedAt time.Time) Receipt {
	return Receipt{
		Kind: kind, BankName: bankName, Choices: state.Choices, AgreedAt: agreedAt, ExpiresAt: state.ExpiresAt,
		WithdrawnAt: state.WithdrawnAt, UseOnly: state.CollectionEnded,
	}
}

// Paths of the web app that the notifications link to.
const (
	DashboardPath = "/data-sharing"
	CDRPolicyPath = "/cdr-policy"
)

// ReceiptEmail gives the CDR receipt. The subject has no data of the consent (DR-1301).
func (c EmailContext) ReceiptEmail(r Receipt) Email {
	brand := c.BrandName
	heading := "You connected " + r.BankName
	intro := "This is your CDR receipt. It is the record of the consent that you gave to " + brand + "."
	dates := []string{
		"You agreed on " + EmailTime(r.AgreedAt) + ".",
		"You chose to share your data for " + SharingPeriodLabel(r.Choices.SharingDays) + ".",
		"Your consent expires on " + EmailDate(r.ExpiresAt) + ".",
	}

	if r.Kind == ReceiptOfWithdrawal {
		heading = "You withdrew your consent for " + r.BankName
		intro = "This is your CDR receipt. It is the record of the consent that you withdrew from " + brand + "."

		ended := "This ended your collection consent and your use consent."
		if r.UseOnly {
			ended = "This ended your use consent. Your collection consent ended before."
		}

		dates = []string{"You withdrew your consent on " + EmailTime(r.WithdrawnAt) + ".", ended}
	}

	paragraphs := []string{
		intro + " " + brand + " is an accredited data recipient of the Consumer Data Right, with the accreditation " +
			"number " + c.AccreditationNumber + ".",
		"Bank: " + r.BankName,
	}

	clusters := r.Choices.DataClusters()
	lists := make([]List, 0, len(clusters))

	for _, cluster := range clusters {
		lists = append(lists, List{Title: cluster.Title, Items: cluster.Permissions, After: len(paragraphs) - 1})
	}

	paragraphs = append(paragraphs, UseStatement(brand), strings.Join(dates, " "))

	if r.Kind == ReceiptOfConsent {
		paragraphs = append(paragraphs, "You can withdraw your consent at any time. Select Stop sharing on the "+
			"Data sharing page, or send an email to "+c.ContactAddress+". We give effect to an email within 2 "+
			"business days.")
	}

	return Email{
		Subject:    "Your CDR receipt from " + brand,
		Heading:    heading,
		Paragraphs: paragraphs,
		Lists:      lists,
		Button:     Link{Text: "Review your data sharing", URL: c.BaseURI + DashboardPath},
		Links:      []Link{{Text: "CDR policy", URL: c.BaseURI + CDRPolicyPath}},
	}
}

// EmailTime is a time of an email in Sydney with its offset from UTC, for example "30 November 2026, 7:00 pm UTC+11"
// (DR-1341).
func EmailTime(t time.Time) string {
	local := t.In(sydney)
	_, offset := local.Zone()

	return local.Format("2 January 2006, 3:04 pm") + " " + utcOffset(offset)
}

// EmailDate is the date of a time in Sydney, for example "28 February 2027" (DR-1341).
func EmailDate(t time.Time) string {
	return t.In(sydney).Format("2 January 2006")
}

// utcOffset gives "UTC", a sign and the hours, with the minutes when they are not zero (UI-0148, UI-0149).
func utcOffset(seconds int) string {
	if seconds == 0 {
		return "UTC"
	}

	sign := "+"
	if seconds < 0 {
		sign, seconds = "-", -seconds
	}

	hours, minutes := seconds/3600, seconds%3600/60
	if minutes == 0 {
		return fmt.Sprintf("UTC%s%d", sign, hours)
	}

	return fmt.Sprintf("UTC%s%d:%02d", sign, hours, minutes)
}
