package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// NinetyDayStore finds the members with a due consent. The domain rule decides for each consent before the send
// (services/datarecipient/design/notifications.md, DR-1279 and DR-1281).
type NinetyDayStore interface {
	// NinetyDayMembers gives each member with a consent that can be due at the time.
	NinetyDayMembers(ctx context.Context, at time.Time) ([]int64, error)
	// NinetyDayConsents gives each consent of the member that its events do not end.
	NinetyDayConsents(ctx context.Context, memberID int64) ([]string, error)
	// DashboardUsedAt gives the zero time for a member with no use of the dashboard.
	DashboardUsedAt(ctx context.Context, memberID int64) (time.Time, error)
	// WithMemberLock runs send when no other sender holds the lock of the member, also in a different process.
	WithMemberLock(ctx context.Context, memberID int64, send func(ctx context.Context) error) (bool, error)
}

// SendNinetyDay sends each member with a due consent one 90-day notification, and gives the number of members that
// can need one (DR-1281, DR-1296).
func (n Notifications) SendNinetyDay(ctx context.Context) (int, error) {
	members, err := n.NinetyDay.NinetyDayMembers(ctx, n.Now())
	if err != nil {
		return 0, fmt.Errorf("read the members with due consents: %w", err)
	}

	var errs []error

	for _, memberID := range members {
		_, err := n.NinetyDay.WithMemberLock(ctx, memberID, func(ctx context.Context) error {
			return n.sendNinetyDay(ctx, memberID)
		})
		if err != nil {
			errs = append(errs, err)
		}
	}

	return len(members), errors.Join(errs...)
}

type dueConsent struct {
	consentID string
	agreedAt  time.Time
	item      domain.NinetyDayItem
}

// sendNinetyDay reads the streams in the lock, so that it lists only the consents that no sender recorded.
func (n Notifications) sendNinetyDay(ctx context.Context, memberID int64) error {
	due, err := n.dueConsents(ctx, memberID)
	if err != nil {
		return err
	}

	if len(due) == 0 {
		return nil
	}

	address, err := n.Members.MemberEmail(ctx, memberID)
	if err != nil {
		return fmt.Errorf("read the address of the member: %w", err)
	}

	emails := n.Emails
	emails.AccreditationNumber = n.Accreditation.AccreditationNumber()

	items := make([]domain.NinetyDayItem, 0, len(due))
	for _, d := range due {
		items = append(items, d.item)
	}

	email := emails.NinetyDayEmail(items)
	if err := n.Mail.SendNotification(ctx, domain.NinetyDayNotification, address.Address, email); err != nil {
		return fmt.Errorf("%w: %w", ErrMailNotSent, err)
	}

	// Each listed consent records the same time of the send (DR-1288). A failure of one record does not stop the
	// others.
	sentAt := n.Now()

	var errs []error

	for _, d := range due {
		if err := n.recordNinetyDay(ctx, d.consentID, sentAt); err != nil {
			errs = append(errs, fmt.Errorf("record the notification: %w", err))
		}
	}

	return errors.Join(errs...)
}

// dueConsents gives the due consents of the member in the sequence of their agreement (DR-1279, DR-1281).
func (n Notifications) dueConsents(ctx context.Context, memberID int64) ([]dueConsent, error) {
	consentIDs, err := n.NinetyDay.NinetyDayConsents(ctx, memberID)
	if err != nil {
		return nil, fmt.Errorf("read the consents of the member: %w", err)
	}

	usedAt, err := n.NinetyDay.DashboardUsedAt(ctx, memberID)
	if err != nil {
		return nil, fmt.Errorf("read the use of the dashboard: %w", err)
	}

	now := n.Now()

	var due []dueConsent

	for _, consentID := range consentIDs {
		recorded, err := n.Store.Read(ctx, ConsentType.StreamType, consentID)
		if err != nil {
			return nil, fmt.Errorf("read the consent: %w", err)
		}

		state, _, err := ConsentType.Fold(consentID, recorded)
		if err != nil {
			return nil, fmt.Errorf("fold the consent: %w", err)
		}

		agreedAt := recorded[0].RecordedAt
		if !state.NinetyDayDue(domain.NinetyDayTimes{AgreedAt: agreedAt, DashboardUsedAt: usedAt}, now) {
			continue
		}

		bank, ok := n.Brands.Brand(state.Choices.BankBrandID)
		if !ok {
			return nil, errors.New("the data recipient has no data holder brand with the brand ID of the consent")
		}

		due = append(due, dueConsent{
			consentID: consentID, agreedAt: agreedAt, item: domain.NewNinetyDayItem(state, bank.Name),
		})
	}

	slices.SortStableFunc(due, func(a, b dueConsent) int { return a.agreedAt.Compare(b.agreedAt) })

	return due, nil
}

// recordNinetyDay tries again one time after a different event of the stream, for example a collection run. The
// record runs also when the job stops, because the email went.
func (n Notifications) recordNinetyDay(ctx context.Context, consentID string, sentAt time.Time) error {
	command := domain.RecordNotification{Kind: domain.NinetyDayNotification, At: sentAt}
	ctx = context.WithoutCancel(ctx)

	err := ConsentType.Execute(ctx, n.Store, consentID, command)
	if errors.Is(err, eventsourcing.ErrVersionConflict) {
		err = ConsentType.Execute(ctx, n.Store, consentID, command)
	}

	return err
}
