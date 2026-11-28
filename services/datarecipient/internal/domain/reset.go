package domain

import (
	"crypto/sha256"
	"time"
)

// ResetValidity is the time for which a reset link is valid, after the request.
const ResetValidity = 30 * time.Minute

// PasswordReset is the reset link of a member. A member has one at most: a new request replaces it.
type PasswordReset struct {
	MemberID  int64
	TokenHash [sha256.Size]byte
	ExpiresAt time.Time
}

func NewPasswordReset(memberID int64, token Token, now time.Time) PasswordReset {
	return PasswordReset{MemberID: memberID, TokenHash: token.Hash, ExpiresAt: now.Add(ResetValidity)}
}
