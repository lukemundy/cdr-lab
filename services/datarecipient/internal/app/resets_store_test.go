package app_test

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func (m *memoryStore) Member(_ context.Context, key string) (domain.Member, bool, error) {
	member, ok := m.members[key]

	return member, ok, nil
}

func (m *memoryStore) RecordSignIn(_ context.Context, memberID int64, at time.Time) error {
	m.signIns[memberID] = at

	return nil
}

func (m *memoryStore) memberOfID(id int64) (domain.Member, bool) {
	for _, member := range m.members {
		if member.ID == id {
			return member, true
		}
	}

	return domain.Member{}, false
}

func (m *memoryStore) ReplacePasswordReset(_ context.Context, reset domain.PasswordReset) error {
	m.removeResets(func(r domain.PasswordReset) bool { return r.MemberID == reset.MemberID })
	m.resets = append(m.resets, reset)

	return nil
}

func (m *memoryStore) PasswordReset(
	_ context.Context, hash [sha256.Size]byte, now time.Time,
) (domain.Member, bool, error) {
	for _, r := range m.resets {
		if r.TokenHash == hash && r.ExpiresAt.After(now) {
			member, ok := m.memberOfID(r.MemberID)

			return member, ok, nil
		}
	}

	return domain.Member{}, false, nil
}

func (m *memoryStore) ResetPassword(
	ctx context.Context, hash [sha256.Size]byte, passwordHash string, now time.Time,
) error {
	member, ok, _ := m.PasswordReset(ctx, hash, now)
	if !ok {
		return app.ErrLinkNotValid
	}

	m.removeResets(func(r domain.PasswordReset) bool { return r.TokenHash == hash })

	member.PasswordHash = passwordHash
	m.members[member.Email.Key] = member

	return nil
}

func (m *memoryStore) DeleteEndedPasswordResets(_ context.Context, now time.Time) (int64, error) {
	before := len(m.resets)
	m.removeResets(func(r domain.PasswordReset) bool { return !r.ExpiresAt.After(now) })

	return int64(before - len(m.resets)), nil
}

func (m *memoryStore) removeResets(remove func(domain.PasswordReset) bool) {
	var kept []domain.PasswordReset

	for _, r := range m.resets {
		if !remove(r) {
			kept = append(kept, r)
		}
	}

	m.resets = kept
}
