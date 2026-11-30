package domain

import (
	"slices"
	"time"
)

// DueNotificationsAt gives the notifications to send at the time. It leaves out the collection expiry notification
// from the expiry time of the use consent, also before the stream records the expiry (DR-1343, DR-1249).
func (s ConsentState) DueNotificationsAt(at time.Time) []NotificationKind {
	due := s.DueNotifications()
	if at.Before(s.ExpiresAt) {
		return due
	}

	return slices.DeleteFunc(due, func(kind NotificationKind) bool { return kind == CollectionExpiryNotification })
}

// CollectionExpiry has the facts of a collection expiry notification (DR-1275, DR-1276). It has no ID and no data of
// the member (DR-1290).
type CollectionExpiry struct {
	BankName string
	// EndedAt is the time of the receipt of the notice from the bank.
	EndedAt      time.Time
	UseExpiresAt time.Time
}

func NewCollectionExpiry(state ConsentState, bankName string) CollectionExpiry {
	return CollectionExpiry{BankName: bankName, EndedAt: state.CollectionEndedAt, UseExpiresAt: state.ExpiresAt}
}

// CollectionExpiryEmail gives the notification of rule 4.18A, with no election to delete (DR-1293). The subject has
// no data of the consent (DR-1301).
func (c EmailContext) CollectionExpiryEmail(n CollectionExpiry) Email {
	brand := c.BrandName

	return Email{
		Subject: brand + " no longer collects your data",
		Heading: n.BankName + " stopped sharing your data with " + brand,
		Paragraphs: []string{
			n.BankName + " stopped sharing your data with " + brand + " on " + EmailTime(n.EndedAt) + ". This ended " +
				"your collection consent, so " + brand + " no longer collects your data from " + n.BankName + ".",
			brand + " keeps the data that it collected, to show it to you, until your use consent expires on " +
				EmailDate(n.UseExpiresAt) + ".",
			"You can withdraw your use consent at any time. Select Delete data on the Data sharing page, or send an " +
				"email to " + c.ContactAddress + ".",
			"After you withdraw your use consent, " + brand + " deletes your data within 1 hour.",
			brand + " deletes all data that it no longer needs, so you do not need to ask for the deletion.",
		},
		Button: Link{Text: "Review your data sharing", URL: c.BaseURI + DashboardPath},
	}
}
