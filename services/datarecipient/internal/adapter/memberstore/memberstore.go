// Package memberstore keeps the members, the member details, the pending sign-ups and the password resets of the data
// recipient in PostgreSQL.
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

var (
	_ app.MemberStore        = Store{}
	_ app.ResetStore         = Store{}
	_ app.MemberDetailsStore = Store{}
	_ app.MemberFinder       = Store{}
	_ app.SignInTimes        = Store{}
)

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

func (s Store) DeletePendingSignUp(ctx context.Context, tokenHash [sha256.Size]byte) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM pending_sign_ups WHERE token_hash = $1", tokenHash[:])

	return err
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

func (s Store) Member(ctx context.Context, emailKey string) (domain.Member, bool, error) {
	return s.member(ctx, "SELECT id, email, email_key, password_hash FROM members WHERE email_key = $1", emailKey)
}

// MemberEmail gives the address of the member with the ID.
func (s Store) MemberEmail(ctx context.Context, memberID int64) (domain.EmailAddress, error) {
	m, found, err := s.member(ctx, "SELECT id, email, email_key, password_hash FROM members WHERE id = $1", memberID)
	if err == nil && !found {
		err = errors.New("no member has the ID")
	}

	return m.Email, err
}

func (s Store) RecordSignIn(ctx context.Context, memberID int64, at time.Time) error {
	_, err := s.pool.Exec(ctx, "UPDATE members SET last_signed_in_at = $2 WHERE id = $1", memberID, at)

	return err
}

func (s Store) LastSignIn(ctx context.Context, memberID int64) (time.Time, error) {
	var at *time.Time
	if err := s.pool.QueryRow(ctx, "SELECT last_signed_in_at FROM members WHERE id = $1", memberID).
		Scan(&at); err != nil {
		return time.Time{}, err
	}

	if at == nil {
		return time.Time{}, errors.New("the member has no sign-in")
	}

	return *at, nil
}

func (s Store) member(ctx context.Context, query string, args ...any) (domain.Member, bool, error) {
	var m domain.Member

	err := s.pool.QueryRow(ctx, query, args...).Scan(&m.ID, &m.Email.Address, &m.Email.Key, &m.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Member{}, false, nil
	}

	if err != nil {
		return domain.Member{}, false, err
	}

	return m, true, nil
}

func (s Store) ReplacePasswordReset(ctx context.Context, reset domain.PasswordReset) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO password_resets (member_id, token_hash, expires_at) VALUES ($1, $2, $3) "+
			"ON CONFLICT (member_id) DO UPDATE SET token_hash = excluded.token_hash, expires_at = excluded.expires_at",
		reset.MemberID, reset.TokenHash[:], reset.ExpiresAt)

	return err
}

func (s Store) PasswordReset(
	ctx context.Context, tokenHash [sha256.Size]byte, now time.Time,
) (domain.Member, bool, error) {
	return s.member(
		ctx,
		"SELECT m.id, m.email, m.email_key, m.password_hash FROM password_resets r "+
			"JOIN members m ON m.id = r.member_id WHERE r.token_hash = $1 AND r.expires_at > $2",
		tokenHash[:],
		now,
	)
}

// ResetPassword deletes the reset first, so that of two uses of one link at the same time only one changes the
// password.
func (s Store) ResetPassword(
	ctx context.Context, tokenHash [sha256.Size]byte, passwordHash string, now time.Time,
) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var memberID int64

		err := tx.QueryRow(ctx,
			"DELETE FROM password_resets WHERE token_hash = $1 AND expires_at > $2 RETURNING member_id",
			tokenHash[:], now,
		).Scan(&memberID)
		if errors.Is(err, pgx.ErrNoRows) {
			return app.ErrLinkNotValid
		}

		if err != nil {
			return err
		}

		_, err = tx.Exec(ctx, "UPDATE members SET password_hash = $1 WHERE id = $2", passwordHash, memberID)

		return err
	})
}

func (s Store) DeleteEndedPasswordResets(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, "DELETE FROM password_resets WHERE expires_at <= $1", now)

	return tag.RowsAffected(), err
}

func (s Store) MemberDetails(ctx context.Context, memberID int64) (domain.MemberDetails, bool, error) {
	var d domain.MemberDetails

	err := s.pool.QueryRow(ctx,
		"SELECT given_names, family_name, date_of_birth, mobile_number, unit, street_number, street_name, suburb, "+
			"state, postcode FROM member_details WHERE member_id = $1",
		memberID,
	).Scan(&d.GivenNames, &d.FamilyName, &d.DateOfBirth, &d.MobileNumber, &d.Unit, &d.StreetNumber, &d.StreetName,
		&d.Suburb, &d.State, &d.Postcode)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.MemberDetails{}, false, nil
	}

	if err != nil {
		return domain.MemberDetails{}, false, err
	}

	return d, true, nil
}

func (s Store) SaveMemberDetails(ctx context.Context, memberID int64, d domain.MemberDetails, now time.Time) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO member_details (member_id, given_names, family_name, date_of_birth, mobile_number, unit, "+
			"street_number, street_name, suburb, state, postcode, updated_at) "+
			"VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) "+
			"ON CONFLICT (member_id) DO UPDATE SET given_names = excluded.given_names, "+
			"family_name = excluded.family_name, date_of_birth = excluded.date_of_birth, "+
			"mobile_number = excluded.mobile_number, unit = excluded.unit, street_number = excluded.street_number, "+
			"street_name = excluded.street_name, suburb = excluded.suburb, state = excluded.state, "+
			"postcode = excluded.postcode, updated_at = excluded.updated_at",
		memberID, d.GivenNames, d.FamilyName, d.DateOfBirth, d.MobileNumber, d.Unit, d.StreetNumber, d.StreetName,
		d.Suburb, d.State, d.Postcode, now)

	return err
}
