package consentstore

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ConsentsWithDueNotifications gives the consents for which the domain rule of the projection found a notification
// that the stream does not record (services/datarecipient/design/notifications.md, DR-1287).
func (s Store) ConsentsWithDueNotifications(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text FROM consents WHERE notification_due ORDER BY given_at`)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// WithConsentLock holds a session advisory lock of the consent on one connection while send runs, so that a request
// and the job of a different process do not send the same notification (DR-1289).
func (s Store) WithConsentLock(
	ctx context.Context, consentID string, send func(ctx context.Context) error,
) (bool, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return false, fmt.Errorf("get a connection for the lock: %w", err)
	}
	defer conn.Release()

	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(hashtextextended($1, 0))", lockKey(consentID)).
		Scan(&locked); err != nil {
		return false, fmt.Errorf("lock the consent: %w", err)
	}

	if !locked {
		return false, nil
	}

	sendErr := send(ctx)

	// The unlock runs also when the browser cancels the request, so that the connection goes back with no lock.
	if _, err := conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(hashtextextended($1, 0))",
		lockKey(consentID)); err != nil {
		// A closed connection ends its locks, and the pool does not use it again.
		_ = conn.Conn().Close(context.WithoutCancel(ctx))

		return true, fmt.Errorf("unlock the consent: %w", err)
	}

	return true, sendErr
}

// lockKey has a prefix, so that a different lock of the database with the same text does not collide.
func lockKey(consentID string) string {
	return "notification/" + consentID
}
