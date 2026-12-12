package consentstore

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// ConsentsWithDueNotifications returns the consents for which the projection's domain rule found a notification that
// the stream does not record (services/datarecipient/design/notifications.md, DR-1287).
func (s Store) ConsentsWithDueNotifications(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text FROM consents WHERE notification_due ORDER BY given_at`)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// WithConsentLock holds a session advisory lock on the consent, on one connection, while send runs, so that a request
// and a job in another process do not send the same notification (DR-1289).
func (s Store) WithConsentLock(
	ctx context.Context, consentID string, send func(ctx context.Context) error,
) (bool, error) {
	return s.withLock(ctx, "notification/"+consentID, send)
}

// WithMemberLock holds the member's lock, so that two senders do not send the same 90-day notification (DR-1289).
func (s Store) WithMemberLock(ctx context.Context, memberID int64, send func(ctx context.Context) error) (bool, error) {
	return s.withLock(ctx, "ninety-day/"+strconv.FormatInt(memberID, 10), send)
}

// withLock returns false when another session holds the lock for the key. The key has a prefix, so that a different
// lock of the database with the same text does not collide.
func (s Store) withLock(ctx context.Context, key string, send func(ctx context.Context) error) (bool, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return false, fmt.Errorf("get a connection for the lock: %w", err)
	}
	defer conn.Release()

	var locked bool
	if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(hashtextextended($1, 0))", key).
		Scan(&locked); err != nil {
		return false, fmt.Errorf("take the lock: %w", err)
	}

	if !locked {
		return false, nil
	}

	sendErr := send(ctx)

	// The unlock runs even when the browser cancels the request, so that the connection returns to the pool with no
	// lock.
	if _, err := conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock(hashtextextended($1, 0))",
		key); err != nil {
		// A closed connection drops its locks, and the pool does not reuse it.
		_ = conn.Conn().Close(context.WithoutCancel(ctx))

		return true, fmt.Errorf("release the lock: %w", err)
	}

	return true, sendErr
}
