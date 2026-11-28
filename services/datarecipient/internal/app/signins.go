package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrNotSignedIn is one error for an unknown address and an incorrect password, so that a sign-in hides the members.
var ErrNotSignedIn = errors.New("the email address or the password is not correct")

type MemberFinder interface {
	Member(ctx context.Context, emailKey string) (domain.Member, bool, error)
}

type SignIns struct {
	Members MemberFinder
	Hasher  PasswordHasher
	// DummyHash is a hash with the parameters of Hasher. A sign-in with no member verifies it, so that its time is
	// the time of an incorrect password.
	DummyHash string
}

// SignIn gives the ID of the member, or ErrNotSignedIn.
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
