package domain_test

import (
	"crypto/sha256"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-0330, DR-0331
func TestATokenHas256BitsAndOnlyItsSHA256GoesToTheDatabase(t *testing.T) {
	var random [domain.TokenBytes]byte
	random[0], random[31] = 1, 2

	token := domain.NewToken(random)

	assert.Len(t, token.Value, 43, "32 bytes in base64url with no padding")
	assert.Equal(t, sha256.Sum256(random[:]), token.Hash)

	hash, ok := domain.HashToken(token.Value)
	require.True(t, ok)
	assert.Equal(t, token.Hash, hash)
}

func TestAValueThatIsNotATokenHasNoHash(t *testing.T) {
	for _, value := range []string{"", "abc", "AQ==", token43Padded(), "not base64 at all, not base64 at all, abcd!"} {
		_, ok := domain.HashToken(value)

		assert.False(t, ok, value)
	}
}

func token43Padded() string {
	return domain.NewToken([domain.TokenBytes]byte{}).Value + "="
}

// Verifies: DR-0332
func TestAPendingSignUpEnds24HoursAfterTheSignUp(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)
	email, err := domain.ParseEmailAddress("name@example.test")
	require.NoError(t, err)

	pending := domain.NewPendingSignUp(email, domain.NewToken([domain.TokenBytes]byte{}), now)

	assert.Equal(t, now.Add(24*time.Hour), pending.ExpiresAt)
}
