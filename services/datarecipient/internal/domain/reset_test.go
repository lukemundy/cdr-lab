package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-0444, DR-0445
func TestAPasswordResetEnds30MinutesAfterTheRequestAndKeepsOnlyTheHashOfTheToken(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

	reset := domain.NewPasswordReset(42, token, now)

	assert.Equal(t, int64(42), reset.MemberID)
	assert.Equal(t, token.Hash, reset.TokenHash)
	assert.Equal(t, now.Add(30*time.Minute), reset.ExpiresAt)
}
