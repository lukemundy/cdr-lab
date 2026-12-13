package domain

import (
	"slices"
	"time"
)

// DueNotificationsAt leaves out the collection expiry notification from the use consent's expiry time, even before
// the stream records the expiry.
func (s ConsentState) DueNotificationsAt(at time.Time) []NotificationKind {
	due := s.DueNotifications()
	if at.Before(s.ExpiresAt) {
		return due
	}

	return slices.DeleteFunc(due, func(kind NotificationKind) bool { return kind == CollectionExpiryNotification })
}

// CollectionExpiry has no ID and no member data.
type CollectionExpiry struct {
	BankName string
	// EndedAt is when the notice from the bank was received.
	EndedAt      time.Time
	UseExpiresAt time.Time
}

func NewCollectionExpiry(state ConsentState, bankName string) CollectionExpiry {
	return CollectionExpiry{BankName: bankName, EndedAt: state.CollectionEndedAt, UseExpiresAt: state.ExpiresAt}
}

// CollectionExpiryEmail has no election to delete, and its subject has no consent data.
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
