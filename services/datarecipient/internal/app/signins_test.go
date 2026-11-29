package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const dummyHash = "hash:dummy"

func (f *fixture) addMember(t *testing.T, address, password string) domain.Member {
	t.Helper()

	email, err := domain.ParseEmailAddress(address)
	require.NoError(t, err)

	member := domain.Member{ID: int64(len(f.store.members) + 1), Email: email, PasswordHash: "hash:" + password}
	f.store.members[email.Key] = member

	return member
}

func (f *fixture) signIns(verified *[]string) app.SignIns {
	return app.SignIns{
		Members: f.store, Hasher: prefixHasher{verified: verified}, DummyHash: dummyHash,
		Now: func() time.Time { return f.now },
	}
}

// Verifies: DR-0404
func TestASignInWithTheAddressAndThePasswordOfAMemberGivesTheMember(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "Name@Example.test", password)

	got, err := f.signIns(nil).SignIn(t.Context(), "name@example.TEST", password)

	require.NoError(t, err)
	assert.Equal(t, member.ID, got)
}

// Verifies: DR-1007
func TestASignInRecordsItsTimeAndAFailedSignInRecordsNothing(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)

	_, err := f.signIns(nil).SignIn(t.Context(), "name@example.test", "an incorrect password")
	require.ErrorIs(t, err, app.ErrNotSignedIn)
	assert.Empty(t, f.store.signIns)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = f.signIns(nil).SignIn(ctx, "name@example.test", password)
	require.NoError(t, err, "a browser that cancels the request does not stop the record")
	assert.Equal(t, map[int64]time.Time{member.ID: f.now}, f.store.signIns)
}

// Verifies: DR-0403
func TestASignInNormalisesThePasswordToNFC(t *testing.T) {
	f := newFixture()
	nfc := "café au lait on the river"
	member := f.addMember(t, "name@example.test", norm.NFC.String(nfc))

	got, err := f.signIns(nil).SignIn(t.Context(), "name@example.test", norm.NFD.String(nfc))

	require.NoError(t, err)
	assert.Equal(t, member.ID, got)
}

// Verifies: DR-0405, DR-0406
func TestAnUnknownAddressAndAnIncorrectPasswordGiveOneErrorAndEachVerifiesAHash(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)

	for name, c := range map[string]struct{ address, password, hash string }{
		"incorrect password": {
			address: "name@example.test", password: "an incorrect password", hash: member.PasswordHash,
		},
		"unknown address":            {address: "other@example.test", password: password, hash: dummyHash},
		"address is not valid":       {address: "not an address", password: password, hash: dummyHash},
		"empty address and password": {address: "", password: "", hash: dummyHash},
	} {
		t.Run(name, func(t *testing.T) {
			var verified []string

			_, err := f.signIns(&verified).SignIn(t.Context(), c.address, c.password)

			require.ErrorIs(t, err, app.ErrNotSignedIn)
			assert.Equal(t, []string{c.hash}, verified)
		})
	}
}

// Verifies: DR-0407
func TestFailedSignInsDoNotLockTheMembership(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)
	signIns := f.signIns(nil)

	for range 20 {
		_, err := signIns.SignIn(t.Context(), "name@example.test", "an incorrect password")
		require.ErrorIs(t, err, app.ErrNotSignedIn)
	}

	got, err := signIns.SignIn(t.Context(), "name@example.test", password)

	require.NoError(t, err)
	assert.Equal(t, member.ID, got)
}
