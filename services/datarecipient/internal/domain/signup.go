package domain

import (
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const (
	// TokenBytes is the size of the random part of a link: 256 bits.
	TokenBytes = 32
	// VerificationValidity is the time for which a verification link is valid, after the sign-up.
	VerificationValidity = 24 * time.Hour
)

// Token is the secret of a link. Only its hash goes to the database.
type Token struct {
	// Value goes in the fragment of the link, in base64url with no padding.
	Value string
	Hash  [sha256.Size]byte
}

func NewToken(random [TokenBytes]byte) Token {
	return Token{Value: base64.RawURLEncoding.EncodeToString(random[:]), Hash: sha256.Sum256(random[:])}
}

// HashToken returns false when value is not the value of a token.
func HashToken(value string) ([sha256.Size]byte, bool) {
	random, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(random) != TokenBytes {
		return [sha256.Size]byte{}, false
	}

	return sha256.Sum256(random), true
}

// PendingSignUp is not a member, and it has no password.
type PendingSignUp struct {
	Email     EmailAddress
	TokenHash [sha256.Size]byte
	ExpiresAt time.Time
}

func NewPendingSignUp(email EmailAddress, token Token, now time.Time) PendingSignUp {
	return PendingSignUp{Email: email, TokenHash: token.Hash, ExpiresAt: now.Add(VerificationValidity)}
}

// Member is the record of a consumer who controls the email address.
type Member struct {
	Email EmailAddress
	// PasswordHash is a PHC string that includes the parameters of the hash.
	PasswordHash string
}
