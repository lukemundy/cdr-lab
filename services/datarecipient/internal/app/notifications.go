package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type NotificationStore interface {
	// ConsentsWithDueNotifications gives each consent whose stream needs a notification.
	ConsentsWithDueNotifications(ctx context.Context) ([]string, error)
	// WithConsentLock runs send when no other sender holds the lock of the consent, also in a different process, and
	// gives false when one does.
	WithConsentLock(ctx context.Context, consentID string, send func(ctx context.Context) error) (bool, error)
}

type MemberAddresses interface {
	MemberEmail(ctx context.Context, memberID int64) (domain.EmailAddress, error)
}

// NotificationMailer sends an email of the notifications area. The kind goes in telemetry (DR-1300).
type NotificationMailer interface {
	SendNotification(ctx context.Context, kind domain.NotificationKind, to string, email domain.Email) error
}

// DataHolderBrands gives a data holder brand in each status, so that a receipt names a bank that is not offered.
type DataHolderBrands interface {
	Brand(brandID string) (domain.Bank, bool)
}

type Accreditation interface {
	AccreditationNumber() string
}

// Notifications sends the CDR receipts, the collection expiry notifications and the 90-day notifications, and records
// each send in the stream of its consent (services/datarecipient/design/notifications.md, DR-1285 to DR-1290).
type Notifications struct {
	Store         eventsourcing.Store
	Due           NotificationStore
	NinetyDay     NinetyDayStore
	Members       MemberAddresses
	Mail          NotificationMailer
	Brands        DataHolderBrands
	Accreditation Accreditation
	// Emails has no accreditation number, because the copy of the Register gives it at the time of the send.
	Emails domain.EmailContext
	Now    func() time.Time
}

// SendDue sends each notification that the consent needs. A consent whose lock a different sender holds is not an
// error, because that sender sends the notifications (DR-1289).
func (n Notifications) SendDue(ctx context.Context, consentID string) error {
	_, err := n.Due.WithConsentLock(ctx, consentID, func(ctx context.Context) error {
		return n.send(ctx, consentID)
	})

	return err
}

// SendAllDue sends the notifications that a request did not send, and gives the number of consents that need one
// (DR-1287).
func (n Notifications) SendAllDue(ctx context.Context) (int, error) {
	consents, err := n.Due.ConsentsWithDueNotifications(ctx)
	if err != nil {
		return 0, fmt.Errorf("read the consents with due notifications: %w", err)
	}

	var errs []error

	for _, consentID := range consents {
		if err := n.SendDue(ctx, consentID); err != nil {
			errs = append(errs, err)
		}
	}

	return len(consents), errors.Join(errs...)
}

// send reads the stream in the lock, so that it sends only what no sender recorded.
func (n Notifications) send(ctx context.Context, consentID string) error {
	recorded, err := n.Store.Read(ctx, ConsentType.StreamType, consentID)
	if err != nil {
		return fmt.Errorf("read the consent: %w", err)
	}

	state, _, err := ConsentType.Fold(consentID, recorded)
	if err != nil {
		return fmt.Errorf("fold the consent: %w", err)
	}

	due := state.DueNotificationsAt(n.Now())
	if len(due) == 0 {
		return nil
	}

	bank, ok := n.Brands.Brand(state.Choices.BankBrandID)
	if !ok {
		return errors.New("the data recipient has no data holder brand with the brand ID of the consent")
	}

	address, err := n.Members.MemberEmail(ctx, state.MemberID)
	if err != nil {
		return fmt.Errorf("read the address of the member: %w", err)
	}

	emails := n.Emails
	emails.AccreditationNumber = n.Accreditation.AccreditationNumber()

	for _, kind := range due {
		var email domain.Email

		switch kind {
		case domain.CollectionExpiryNotification:
			email = emails.CollectionExpiryEmail(domain.NewCollectionExpiry(state, bank.Name))
		case domain.ReceiptOfConsent, domain.ReceiptOfWithdrawal:
			email = emails.ReceiptEmail(domain.NewReceipt(kind, state, bank.Name, recorded[0].RecordedAt))
		case domain.NinetyDayNotification:
			// One 90-day notification lists each due consent of the member, so SendNinetyDay sends it.
			continue
		}

		if err := n.Mail.SendNotification(ctx, kind, address.Address, email); err != nil {
			return fmt.Errorf("%w: %w", ErrMailNotSent, err)
		}

		// The record runs also when the browser cancels the request, because the email went.
		err := ConsentType.Execute(context.WithoutCancel(ctx), n.Store, consentID,
			domain.RecordNotification{Kind: kind, At: n.Now()})
		if err != nil {
			return fmt.Errorf("record the notification: %w", err)
		}
	}

	return nil
}
