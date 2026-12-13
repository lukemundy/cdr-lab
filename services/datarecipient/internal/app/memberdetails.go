package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type MemberDetailsStore interface {
	// MemberDetails returns false when the member has no member details.
	MemberDetails(ctx context.Context, memberID int64) (domain.MemberDetails, bool, error)
	SaveMemberDetails(ctx context.Context, memberID int64, details domain.MemberDetails, now time.Time) error
}

type MemberDetails struct {
	Store MemberDetailsStore
	Now   func() time.Time
}

func (m MemberDetails) Read(ctx context.Context, memberID int64) (domain.MemberDetails, bool, error) {
	details, found, err := m.Store.MemberDetails(ctx, memberID)
	if err != nil {
		return domain.MemberDetails{}, false, fmt.Errorf("read member details: %w", err)
	}

	return details, found, nil
}

// Save stores nothing when it returns a domain.ValidationError.
func (m MemberDetails) Save(ctx context.Context, memberID int64, form domain.MemberDetailsForm) error {
	now := m.Now()

	details, err := domain.CheckMemberDetails(form, now)
	if err != nil {
		return err
	}

	if err := m.Store.SaveMemberDetails(ctx, memberID, details, now); err != nil {
		return fmt.Errorf("save member details: %w", err)
	}

	return nil
}
