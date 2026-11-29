// Package app contains the use cases of the data recipient and the ports that the adapters implement.
package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var (
	// ErrMailNotSent is the error of an email that the mail server did not take. A sign-up then kept nothing.
	ErrMailNotSent = errors.New("the email was not sent")
	// ErrLinkNotValid is one error for a link that is not valid, has expired or was used, and for an address that
	// got a member after the sign-up.
	ErrLinkNotValid = errors.New("the link does not work")
	// ErrMemberExists is the error of MemberStore.AddMember for an address that has a member.
	ErrMemberExists = errors.New("the email address has a member")
)

type MemberStore interface {
	HasMember(ctx context.Context, emailKey string) (bool, error)
	AddPendingSignUp(ctx context.Context, pending domain.PendingSignUp) error
	DeletePendingSignUp(ctx context.Context, tokenHash [sha256.Size]byte) error
	// PendingSignUp returns false when no pending sign-up that ends after now has the token hash.
	PendingSignUp(ctx context.Context, tokenHash [sha256.Size]byte, now time.Time) (domain.PendingSignUp, bool, error)
	// AddMember adds the member and ends each pending sign-up of its address, in one transaction, when the pending
	// sign-up of tokenHash ends after now. It returns ErrLinkNotValid when it does not, and ErrMemberExists when the
	// address has a member.
	AddMember(ctx context.Context, member domain.Member, tokenHash [sha256.Size]byte, now time.Time) error
	// DeleteEndedSignUps deletes each pending sign-up that ended at or before now, and returns their number.
	DeleteEndedSignUps(ctx context.Context, now time.Time) (int64, error)
}

type Mailer interface {
	Send(ctx context.Context, to string, email domain.Email) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) (bool, error)
}

type SignUps struct {
	Members MemberStore
	Mail    Mailer
	Hasher  PasswordHasher
	// BrandName is the brand name of the instance.
	BrandName string
	// BaseURI is the base URI of the web app, with no trailing slash.
	BaseURI string
	Now     func() time.Time
	// Random fills b with bytes from a cryptographic random source.
	Random func(b []byte)
}

// SignUp returns a domain.ValidationError for an address that is not valid, and ErrMailNotSent. For each other
// address, the result does not show if the address has a member.
func (s SignUps) SignUp(ctx context.Context, address string) error {
	email, err := domain.ParseEmailAddress(address)
	if err != nil {
		return err
	}

	member, err := s.Members.HasMember(ctx, email.Key)
	if err != nil {
		return fmt.Errorf("find the member of the address: %w", err)
	}

	links := domain.EmailContext{BrandName: s.BrandName, BaseURI: s.BaseURI}
	if member {
		return s.send(ctx, email, links.MemberEmail())
	}

	var random [domain.TokenBytes]byte
	s.Random(random[:])
	token := domain.NewToken(random)

	// The pending sign-up goes first, so that the link works as soon as the email arrives (DR-0346).
	pending := domain.NewPendingSignUp(email, token, s.Now())
	if err := s.Members.AddPendingSignUp(ctx, pending); err != nil {
		return fmt.Errorf("keep the pending sign-up: %w", err)
	}

	if err := s.send(ctx, email, links.VerificationEmail(token)); err != nil {
		// The deletion runs also when the consumer leaves, so that a failed send keeps no pending sign-up (DR-0502).
		if deleteErr := s.Members.DeletePendingSignUp(context.WithoutCancel(ctx), pending.TokenHash); deleteErr != nil {
			return errors.Join(err, fmt.Errorf("delete the pending sign-up: %w", deleteErr))
		}

		return err
	}

	return nil
}

func (s SignUps) send(ctx context.Context, email domain.EmailAddress, message domain.Email) error {
	return send(ctx, s.Mail, email, message)
}

func send(ctx context.Context, mail Mailer, email domain.EmailAddress, message domain.Email) error {
	if err := mail.Send(ctx, email.Address, message); err != nil {
		return fmt.Errorf("%w: %w", ErrMailNotSent, err)
	}

	return nil
}

// Verification is the token of the link of a pending sign-up and the password that the consumer sets on its page.
type Verification struct {
	Token    string
	Password string
}

// Verify makes the member of the pending sign-up of the token, with the password. It returns ErrLinkNotValid, or a
// domain.ValidationError for a password that does not obey the rules.
func (s SignUps) Verify(ctx context.Context, verification Verification) error {
	hash, ok := domain.HashToken(verification.Token)
	if !ok {
		return ErrLinkNotValid
	}

	pending, ok, err := s.Members.PendingSignUp(ctx, hash, s.Now())
	if err != nil {
		return fmt.Errorf("find the pending sign-up: %w", err)
	}

	if !ok {
		return ErrLinkNotValid
	}

	password, err := domain.CheckPassword(
		verification.Password, domain.PasswordContext{BrandName: s.BrandName, Email: pending.Email},
	)
	if err != nil {
		return err
	}

	passwordHash, err := s.Hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash the password: %w", err)
	}

	err = s.Members.AddMember(ctx, domain.Member{Email: pending.Email, PasswordHash: passwordHash}, hash, s.Now())
	if errors.Is(err, ErrMemberExists) || errors.Is(err, ErrLinkNotValid) {
		return ErrLinkNotValid
	}

	if err != nil {
		return fmt.Errorf("add the member: %w", err)
	}

	return nil
}

// DeleteEndedSignUps deletes each pending sign-up that has ended.
func (s SignUps) DeleteEndedSignUps(ctx context.Context) (int64, error) {
	return s.Members.DeleteEndedSignUps(ctx, s.Now())
}
