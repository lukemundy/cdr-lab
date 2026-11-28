// Package memberstore keeps the members and the pending sign-ups of the data recipient in PostgreSQL.
package memberstore

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type Store struct {
	pool *pgxpool.Pool
}

var _ app.MemberStore = Store{}

func New(pool *pgxpool.Pool) Store {
	return Store{pool: pool}
}

func (s Store) HasMember(ctx context.Context, emailKey string) (bool, error) {
	var exists bool

	err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT FROM members WHERE email_key = $1)", emailKey).Scan(&exists)

	return exists, err
}

func (s Store) AddPendingSignUp(ctx context.Context, pending domain.PendingSignUp) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO pending_sign_ups (email, email_key, token_hash, expires_at) VALUES ($1, $2, $3, $4)",
		pending.Email.Address, pending.Email.Key, pending.TokenHash[:], pending.ExpiresAt)

	return err
}

func (s Store) PendingSignUp(
	ctx context.Context, tokenHash [sha256.Size]byte, now time.Time,
) (domain.PendingSignUp, bool, error) {
	pending := domain.PendingSignUp{TokenHash: tokenHash}

	err := s.pool.QueryRow(ctx,
		"SELECT email, email_key, expires_at FROM pending_sign_ups WHERE token_hash = $1 AND expires_at > $2",
		tokenHash[:], now,
	).Scan(&pending.Email.Address, &pending.Email.Key, &pending.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PendingSignUp{}, false, nil
	}

	if err != nil {
		return domain.PendingSignUp{}, false, err
	}

	return pending, true, nil
}

// AddMember first locks each pending sign-up of the address, in the sequence of the IDs. Of two at the same time for
// one
// address, the second thus waits for the first, and then finds its pending sign-up deleted.
func (s Store) AddMember(ctx context.Context, member domain.Member, tokenHash [sha256.Size]byte, now time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			"SELECT FROM pending_sign_ups WHERE email_key = $1 ORDER BY id FOR UPDATE", member.Email.Key,
		); err != nil {
			return err
		}

		deleted, err := tx.Exec(ctx,
			"DELETE FROM pending_sign_ups WHERE token_hash = $1 AND email_key = $2 AND expires_at > $3",
			tokenHash[:], member.Email.Key, now)
		if err != nil {
			return err
		}

		if deleted.RowsAffected() == 0 {
			return app.ErrLinkNotValid
		}

		inserted, err := tx.Exec(ctx,
			"INSERT INTO members (email, email_key, password_hash, created_at) VALUES ($1, $2, $3, $4) "+
				"ON CONFLICT (email_key) DO NOTHING",
			member.Email.Address, member.Email.Key, member.PasswordHash, now)
		if err != nil {
			return err
		}

		if inserted.RowsAffected() == 0 {
			return app.ErrMemberExists
		}

		_, err = tx.Exec(ctx, "DELETE FROM pending_sign_ups WHERE email_key = $1", member.Email.Key)

		return err
	})
}

func (s Store) DeleteEndedSignUps(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM pending_sign_ups WHERE expires_at <= $1", now)

	return tag.RowsAffected(), err
}
