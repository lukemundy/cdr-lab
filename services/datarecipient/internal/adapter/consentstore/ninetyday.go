package consentstore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var (
	_ app.NinetyDayStore = Store{}
	_ app.DashboardUses  = Store{}
)

// RecordDashboardUse stores each member's latest use time (services/datarecipient/design/notifications.md, DR-1278).
func (s Store) RecordDashboardUse(ctx context.Context, memberID int64, at time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO dashboard_uses (member_id, used_at) VALUES ($1, $2)
		ON CONFLICT (member_id) DO UPDATE SET used_at = GREATEST(dashboard_uses.used_at, excluded.used_at)`,
		memberID, at)

	return err
}

func (s Store) DashboardUsedAt(ctx context.Context, memberID int64) (time.Time, error) {
	var usedAt time.Time

	err := s.pool.QueryRow(ctx, "SELECT used_at FROM dashboard_uses WHERE member_id = $1", memberID).Scan(&usedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}

	return usedAt, err
}

// NinetyDayMembers returns each member with a consent whose clock started 90 days before the time. The threshold comes
// from Go, so that the session time zone does not affect 90 × 24 hours (DR-1279).
func (s Store) NinetyDayMembers(ctx context.Context, at time.Time) ([]int64, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT c.member_id FROM consents c LEFT JOIN dashboard_uses d USING (member_id)
		WHERE c.ninety_day_from IS NOT NULL AND c.expires_at > $1 AND GREATEST(c.ninety_day_from, d.used_at) <= $2
		ORDER BY c.member_id`,
		at, at.Add(-domain.NinetyDays))
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

// NinetyDayConsents returns each of the member's consents that its events have not ended, oldest first.
func (s Store) NinetyDayConsents(ctx context.Context, memberID int64) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text FROM consents WHERE member_id = $1 AND ninety_day_from IS NOT NULL
		ORDER BY given_at, consent_id`,
		memberID)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func ninetyDayFrom(state domain.ConsentState, agreedAt time.Time) *time.Time {
	from, ok := state.NinetyDayFrom(agreedAt)
	if !ok {
		return nil
	}

	return &from
}
