package memberstore_test

import (
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

var now = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func newStore(t *testing.T) (memberstore.Store, *pgxpool.Pool) {
	t.Helper()

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	return memberstore.New(databasetest.AsRole(t, pool, "datarecipient_app")), pool
}

func address(t *testing.T, value string) domain.EmailAddress {
	t.Helper()

	email, err := domain.ParseEmailAddress(value)
	require.NoError(t, err)

	return email
}

func pendingSignUp(t *testing.T, store memberstore.Store, email domain.EmailAddress, n byte) domain.Token {
	t.Helper()

	token := domain.NewToken([domain.TokenBytes]byte{n})
	require.NoError(t, store.AddPendingSignUp(t.Context(), domain.NewPendingSignUp(email, token, now)))

	return token
}

// Verifies: DR-0306, DR-0345
func TestAPendingSignUpIsFoundByTheHashOfItsTokenUntilItEnds(t *testing.T) {
	store, _ := newStore(t)
	email := address(t, "Name@Example.test")
	token := pendingSignUp(t, store, email, 1)

	got, ok, err := store.PendingSignUp(t.Context(), token.Hash, now.Add(24*time.Hour-time.Second))
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, email, got.Email)

	_, ok, err = store.PendingSignUp(t.Context(), token.Hash, now.Add(24*time.Hour))
	require.NoError(t, err)
	assert.False(t, ok, "the link expires 24 hours after the sign-up")
}

// Verifies: DR-0331
func TestTheStoreKeepsOnlyTheHashOfTheToken(t *testing.T) {
	store, pool := newStore(t)
	token := pendingSignUp(t, store, address(t, "name@example.test"), 1)

	var count int
	require.NoError(t, pool.QueryRow(t.Context(),
		"SELECT count(*) FROM pending_sign_ups WHERE token_hash = $1 AND position($2::bytea IN token_hash) = 0",
		token.Hash[:], []byte(token.Value)).Scan(&count))
	assert.Equal(t, 1, count)
}

// Verifies: DR-0334, DR-0335, DR-0306
func TestAddMemberMakesTheMemberAndEndsEachPendingSignUpOfTheAddress(t *testing.T) {
	store, _ := newStore(t)
	first := pendingSignUp(t, store, address(t, "name@example.test"), 1)
	second := pendingSignUp(t, store, address(t, "NAME@example.test"), 2)
	other := pendingSignUp(t, store, address(t, "other@example.test"), 3)

	member := domain.Member{Email: address(t, "NAME@example.test"), PasswordHash: "an invented hash"}
	require.NoError(t, store.AddMember(t.Context(), member, second.Hash, now))

	exists, err := store.HasMember(t.Context(), "name@example.test")
	require.NoError(t, err)
	assert.True(t, exists)

	_, ok, err := store.PendingSignUp(t.Context(), first.Hash, now)
	require.NoError(t, err)
	assert.False(t, ok, "the other link of the address does not work")

	require.ErrorIs(t, store.AddMember(t.Context(), member, first.Hash, now), app.ErrLinkNotValid)

	_, ok, err = store.PendingSignUp(t.Context(), other.Hash, now)
	require.NoError(t, err)
	assert.True(t, ok, "a pending sign-up of a different address stays")
}

func TestAddMemberForAnAddressWithAMemberIsAnErrorAndKeepsThePendingSignUp(t *testing.T) {
	store, _ := newStore(t)
	email := address(t, "name@example.test")
	require.NoError(t, store.AddMember(t.Context(), domain.Member{Email: email, PasswordHash: "h"},
		pendingSignUp(t, store, email, 1).Hash, now))
	late := pendingSignUp(t, store, email, 2)

	err := store.AddMember(t.Context(), domain.Member{Email: email, PasswordHash: "h2"}, late.Hash, now)

	require.ErrorIs(t, err, app.ErrMemberExists)
}

// Two links of one address submitted at the same time make one member, and the other link returns ErrLinkNotValid.
// Verifies: DR-0335
func TestOfTwoLinksSubmittedAtTheSameTimeOnlyOneMakesTheMember(t *testing.T) {
	store, pool := newStore(t)

	for round := range 10 {
		email := address(t, "round"+string(rune('a'+round))+"@example.test")
		tokens := []domain.Token{
			pendingSignUp(t, store, email, byte(2*round+1)),
			pendingSignUp(t, store, email, byte(2*round+2)),
		}

		errs := make([]error, len(tokens))

		var wg sync.WaitGroup
		for i, token := range tokens {
			wg.Go(func() {
				errs[i] = store.AddMember(t.Context(), domain.Member{Email: email, PasswordHash: "h"}, token.Hash, now)
			})
		}

		wg.Wait()

		var succeeded int

		for _, err := range errs {
			if err == nil {
				succeeded++
				continue
			}

			require.ErrorIs(t, err, app.ErrLinkNotValid)
		}

		assert.Equal(t, 1, succeeded)
	}

	var members int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM members").Scan(&members))
	assert.Equal(t, 10, members)
}

// Verifies: DR-0338
func TestDeleteEndedSignUpsDeletesOnlyThePendingSignUpsThatEnded(t *testing.T) {
	store, _ := newStore(t)
	old := pendingSignUp(t, store, address(t, "old@example.test"), 1)
	recent := domain.NewToken([domain.TokenBytes]byte{2})
	require.NoError(t, store.AddPendingSignUp(t.Context(),
		domain.NewPendingSignUp(address(t, "new@example.test"), recent, now.Add(time.Hour))))

	deleted, err := store.DeleteEndedSignUps(t.Context(), now.Add(24*time.Hour))

	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	_, ok, err := store.PendingSignUp(t.Context(), recent.Hash, now)
	require.NoError(t, err)
	assert.True(t, ok)

	_, ok, err = store.PendingSignUp(t.Context(), old.Hash, now)
	require.NoError(t, err)
	assert.False(t, ok)
}

// Verifies: DR-0502
func TestTheDeletionOfAPendingSignUpKeepsTheOtherPendingSignUpsOfTheAddress(t *testing.T) {
	store, _ := newStore(t)
	email := address(t, "name@example.test")
	first := pendingSignUp(t, store, email, 1)
	second := pendingSignUp(t, store, email, 2)

	require.NoError(t, store.DeletePendingSignUp(t.Context(), first.Hash))

	_, ok, err := store.PendingSignUp(t.Context(), first.Hash, now)
	require.NoError(t, err)
	assert.False(t, ok)

	_, ok, err = store.PendingSignUp(t.Context(), second.Hash, now)
	require.NoError(t, err)
	assert.True(t, ok)
}

// Verifies: DR-1285
func TestMemberEmailGivesTheAddressOfTheMember(t *testing.T) {
	store, _ := newStore(t)
	token := pendingSignUp(t, store, address(t, "Name@Example.test"), 1)
	require.NoError(t, store.AddMember(t.Context(), domain.Member{
		Email: address(t, "Name@Example.test"), PasswordHash: "an invented hash",
	}, token.Hash, now))

	member, found, err := store.Member(t.Context(), "name@example.test")
	require.NoError(t, err)
	require.True(t, found)

	email, err := store.MemberEmail(t.Context(), member.ID)
	require.NoError(t, err)
	assert.Equal(t, address(t, "Name@Example.test"), email)

	_, err = store.MemberEmail(t.Context(), member.ID+1)
	require.Error(t, err, "no member with this ID")
}
