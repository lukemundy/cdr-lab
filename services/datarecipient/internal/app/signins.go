package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrNotSignedIn is one error for an unknown address and an incorrect password, so that sign-in does not reveal who is
// a member.
var ErrNotSignedIn = errors.New("the email address or the password is not correct")

type MemberFinder interface {
	Member(ctx context.Context, emailKey string) (domain.Member, bool, error)
	// RecordSignIn stores the sign-in time for the x-fapi-auth-date of the collection runs (DR-1007).
	RecordSignIn(ctx context.Context, memberID int64, at time.Time) error
}

type SignIns struct {
	Members MemberFinder
	Now     func() time.Time
	Hasher  PasswordHasher
	// DummyHash is a hash with Hasher's parameters. A sign-in with no member verifies against it, so that its duration
	// matches that of an incorrect password.
	DummyHash string
}

// SignIn returns the member's ID, or ErrNotSignedIn.
func (s SignIns) SignIn(ctx context.Context, address, password string) (int64, error) {
	member, found, err := s.member(ctx, address)
	if err != nil {
		return 0, err
	}

	hash := s.DummyHash
	if found {
		hash = member.PasswordHash
	}

	ok, err := s.Hasher.Verify(hash, domain.NormalisePassword(password))
	if err != nil {
		return 0, fmt.Errorf("verify the password: %w", err)
	}

	if !found || !ok {
		return 0, ErrNotSignedIn
	}

	// The record does not stop when the browser cancels the request, because the session starts after it.
	if err := s.Members.RecordSignIn(context.WithoutCancel(ctx), member.ID, s.Now()); err != nil {
		return 0, fmt.Errorf("record the sign-in: %w", err)
	}

	return member.ID, nil
}

func (s SignIns) member(ctx context.Context, address string) (domain.Member, bool, error) {
	email, err := domain.ParseEmailAddress(address)
	if err != nil {
		return domain.Member{}, false, nil //nolint:nilerr // an address that is not valid has no member
	}

	member, found, err := s.Members.Member(ctx, email.Key)
	if err != nil {
		return domain.Member{}, false, fmt.Errorf("find the member of the address: %w", err)
	}

	return member, found, nil
}
