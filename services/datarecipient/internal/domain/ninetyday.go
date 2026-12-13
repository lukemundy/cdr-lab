package domain

import "time"

// NinetyDays is 90 × 24 hours, regardless of time zone.
const NinetyDays = 90 * 24 * time.Hour

// NinetyDayFrom returns the clock's start from the events only, because the dashboard use is a time that belongs to the
// member. It gives false when the events end the consent.
func (s ConsentState) NinetyDayFrom(agreedAt time.Time) (time.Time, bool) {
	if s.Outcome != ConsentAuthorised || s.Withdrawn || s.Expired {
		return time.Time{}, false
	}

	return latest(agreedAt, s.Notified[NinetyDayNotification]), true
}

// NinetyDayTimes are the member's times that start a consent's clock, together with the events.
type NinetyDayTimes struct {
	AgreedAt        time.Time
	DashboardUsedAt time.Time
}

// NinetyDayDue is true even for a consent whose collection the bank ended, because its use consent is current.
func (s ConsentState) NinetyDayDue(times NinetyDayTimes, at time.Time) bool {
	from, ok := s.NinetyDayFrom(times.AgreedAt)

	return ok && at.Before(s.ExpiresAt) && !at.Before(latest(from, times.DashboardUsedAt).Add(NinetyDays))
}

// handleNinetyDay rejects a record when the consent is not current, or when the stream records a 90-day notification in
// the 90 days before the send. The dashboard use is not in the stream, so the app checks it before the send.
func handleNinetyDay(state ConsentState, c RecordNotification) ([]ConsentEvent, error) {
	_, current := state.NinetyDayFrom(time.Time{})
	last, notified := state.Notified[NinetyDayNotification]

	if !current || !c.At.Before(state.ExpiresAt) || (notified && c.At.Before(last.Add(NinetyDays))) {
		return nil, ErrNotificationNotDue
	}

	return []ConsentEvent{NotificationSent{Kind: c.Kind, SentAt: c.At}}, nil
}

func latest(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}

	return a
}

// NinetyDayItem has no ID and no member data.
type NinetyDayItem struct {
	BankName string
	// ExpiresAt is the end of the use consent.
	ExpiresAt       time.Time
	CollectionEnded bool
}

func NewNinetyDayItem(state ConsentState, bankName string) NinetyDayItem {
	return NinetyDayItem{BankName: bankName, ExpiresAt: state.ExpiresAt, CollectionEnded: state.CollectionEnded}
}

// NinetyDayEmail puts no consent data in the subject.
func (c EmailContext) NinetyDayEmail(items []NinetyDayItem) Email {
	brand := c.BrandName
	paragraphs := []string{
		"Your consent to share your data with " + brand + " is still current. " + brand + " is an accredited data " +
			"recipient of the Consumer Data Right, with the accreditation number " + c.AccreditationNumber + ".",
		UseStatement(brand),
	}

	for _, item := range items {
		text := item.BankName + ": your consent is still current. Your use consent expires on " +
			EmailDate(item.ExpiresAt) + "."
		if item.CollectionEnded {
			text += " " + item.BankName + " stopped the sharing, so " + brand + " does not collect your data from " +
				item.BankName + "."
		}

		paragraphs = append(paragraphs, text)
	}

	paragraphs = append(paragraphs, "You can review and withdraw each consent at any time on the Data sharing page.")

	return Email{
		Subject:    "Your data sharing with " + brand + " is still on",
		Heading:    "Your data sharing is still on",
		Paragraphs: paragraphs,
		Button:     Link{Text: "Review your data sharing", URL: c.BaseURI + DashboardPath},
	}
}
