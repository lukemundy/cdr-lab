package memberstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func member(t *testing.T, store memberstore.Store, value string) domain.Member {
	t.Helper()

	email := address(t, value)
	require.NoError(t, store.AddMember(t.Context(), domain.Member{Email: email, PasswordHash: "old hash"},
		pendingSignUp(t, store, email, 200).Hash, now))

	got, ok, err := store.Member(t.Context(), email.Key)
	require.NoError(t, err)
	require.True(t, ok)

	return got
}

func reset(t *testing.T, store memberstore.Store, m domain.Member, n byte) domain.Token {
	t.Helper()

	token := domain.NewToken([domain.TokenBytes]byte{n})
	require.NoError(t, store.ReplacePasswordReset(t.Context(), domain.NewPasswordReset(m.ID, token, now)))

	return token
}

// Verifies: DR-0404
func TestMemberFindsTheMemberOfTheKeyWithItsIDAndHash(t *testing.T) {
	store, _ := newStore(t)
	added := member(t, store, "Name@Example.test")

	assert.NotZero(t, added.ID)
	assert.Equal(t, "Name@Example.test", added.Email.Address)
	assert.Equal(t, "old hash", added.PasswordHash)

	_, ok, err := store.Member(t.Context(), "other@example.test")
	require.NoError(t, err)
	assert.False(t, ok)
}

// Verifies: DR-0445
func TestAResetLinkWorksFor30MinutesAndANewRequestReplacesIt(t *testing.T) {
	store, _ := newStore(t)
	m := member(t, store, "name@example.test")
	first := reset(t, store, m, 1)

	got, ok, err := store.PasswordReset(t.Context(), first.Hash, now.Add(30*time.Minute-time.Second))
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, m, got)

	_, ok, err = store.PasswordReset(t.Context(), first.Hash, now.Add(30*time.Minute))
	require.NoError(t, err)
	assert.False(t, ok, "the link expires 30 minutes after the request")

	second := reset(t, store, m, 2)

	_, ok, err = store.PasswordReset(t.Context(), first.Hash, now)
	require.NoError(t, err)
	assert.False(t, ok, "a new request makes the earlier link not valid")

	_, ok, err = store.PasswordReset(t.Context(), second.Hash, now)
	require.NoError(t, err)
	assert.True(t, ok)
}

// Verifies: DR-0445, DR-0448
func TestResetPasswordChangesTheHashAndTheLinkWorksOneTime(t *testing.T) {
	store, _ := newStore(t)
	m := member(t, store, "name@example.test")
	token := reset(t, store, m, 1)

	require.NoError(t, store.ResetPassword(t.Context(), token.Hash, "new hash", now))

	got, _, err := store.Member(t.Context(), m.Email.Key)
	require.NoError(t, err)
	assert.Equal(t, "new hash", got.PasswordHash)

	require.ErrorIs(t, store.ResetPassword(t.Context(), token.Hash, "third hash", now), app.ErrLinkNotValid)
}

func TestResetPasswordWithALinkThatExpiredDoesNotChangeTheHash(t *testing.T) {
	store, _ := newStore(t)
	m := member(t, store, "name@example.test")
	token := reset(t, store, m, 1)

	err := store.ResetPassword(t.Context(), token.Hash, "new hash", now.Add(30*time.Minute))

	require.ErrorIs(t, err, app.ErrLinkNotValid)

	got, _, err := store.Member(t.Context(), m.Email.Key)
	require.NoError(t, err)
	assert.Equal(t, "old hash", got.PasswordHash)
}

// Verifies: DR-0445
func TestDeleteEndedPasswordResetsDeletesOnlyTheResetsThatEnded(t *testing.T) {
	store, _ := newStore(t)
	old := reset(t, store, member(t, store, "old@example.test"), 1)
	recentMember := member(t, store, "new@example.test")
	recent := domain.NewToken([domain.TokenBytes]byte{2})
	require.NoError(t, store.ReplacePasswordReset(t.Context(),
		domain.NewPasswordReset(recentMember.ID, recent, now.Add(time.Hour))))

	deleted, err := store.DeleteEndedPasswordResets(t.Context(), now.Add(time.Hour))

	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	_, ok, err := store.PasswordReset(t.Context(), recent.Hash, now.Add(time.Hour))
	require.NoError(t, err)
	assert.True(t, ok)

	_, ok, err = store.PasswordReset(t.Context(), old.Hash, now)
	require.NoError(t, err)
	assert.False(t, ok)
}
