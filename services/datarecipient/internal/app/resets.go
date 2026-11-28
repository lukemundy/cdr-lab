package app

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type ResetStore interface {
	MemberFinder
	// ReplacePasswordReset keeps the reset in place of each earlier reset of the member.
	ReplacePasswordReset(ctx context.Context, reset domain.PasswordReset) error
	// PasswordReset gives the member of the reset of tokenHash, when the reset ends after now.
	PasswordReset(ctx context.Context, tokenHash [sha256.Size]byte, now time.Time) (domain.Member, bool, error)
	// ResetPassword ends the reset of tokenHash and changes the password hash of its member, in one transaction, when
	// the reset ends after now. It returns ErrLinkNotValid when it does not.
	ResetPassword(ctx context.Context, tokenHash [sha256.Size]byte, passwordHash string, now time.Time) error
	DeleteEndedPasswordResets(ctx context.Context, now time.Time) (int64, error)
}

type SessionEnder interface {
	EndAllOf(memberID int64)
}

type PasswordResets struct {
	Members   ResetStore
	Mail      Mailer
	Hasher    PasswordHasher
	Sessions  SessionEnder
	BrandName string
	// BaseURI is the base URI of the web app, with no trailing slash.
	BaseURI string
	Now     func() time.Time
	// Random fills b with bytes from a cryptographic random source.
	Random func(b []byte)
}

// Request sends the reset email when a member has the address. It returns a domain.ValidationError for an address
// that is not valid, and ErrMailNotSent. The caller gives the same response for each other result.
func (r PasswordResets) Request(ctx context.Context, address string) error {
	email, err := domain.ParseEmailAddress(address)
	if err != nil {
		return err
	}

	member, found, err := r.Members.Member(ctx, email.Key)
	if err != nil {
		return fmt.Errorf("find the member of the address: %w", err)
	}

	if !found {
		return nil
	}

	var random [domain.TokenBytes]byte
	r.Random(random[:])
	token := domain.NewToken(random)

	// The reset goes first, so that the link of each email that the member gets works.
	if err := r.Members.ReplacePasswordReset(ctx, domain.NewPasswordReset(member.ID, token, r.Now())); err != nil {
		return fmt.Errorf("keep the password reset: %w", err)
	}

	return send(ctx, r.Mail, member.Email, r.emails().ResetEmail(token))
}

// Reset changes the password of the member of the link, and ends each session of the member. It returns
// ErrLinkNotValid, a domain.ValidationError for a password that does not obey the rules, and ErrMailNotSent after
// the change when the email for a changed password fails.
func (r PasswordResets) Reset(ctx context.Context, verification Verification) error {
	hash, ok := domain.HashToken(verification.Token)
	if !ok {
		return ErrLinkNotValid
	}

	member, ok, err := r.Members.PasswordReset(ctx, hash, r.Now())
	if err != nil {
		return fmt.Errorf("find the password reset: %w", err)
	}

	if !ok {
		return ErrLinkNotValid
	}

	password, err := domain.CheckPassword(
		verification.Password, domain.PasswordContext{BrandName: r.BrandName, Email: member.Email},
	)
	if err != nil {
		return err
	}

	passwordHash, err := r.Hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash the password: %w", err)
	}

	if err := r.Members.ResetPassword(ctx, hash, passwordHash, r.Now()); err != nil {
		return fmt.Errorf("reset the password: %w", err)
	}

	r.Sessions.EndAllOf(member.ID)

	return send(ctx, r.Mail, member.Email, r.emails().PasswordChangedEmail())
}

func (r PasswordResets) DeleteEndedPasswordResets(ctx context.Context) (int64, error) {
	return r.Members.DeleteEndedPasswordResets(ctx, r.Now())
}

func (r PasswordResets) emails() domain.EmailContext {
	return domain.EmailContext{BrandName: r.BrandName, BaseURI: r.BaseURI}
}
