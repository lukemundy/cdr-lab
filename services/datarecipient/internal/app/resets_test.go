package app_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const newPassword = "a new password for the quiet river"

// memorySessions records each member whose sessions ended.
type memorySessions struct{ ended []int64 }

func (m *memorySessions) EndAllOf(memberID int64) { m.ended = append(m.ended, memberID) }

func (f *fixture) resets(sessions *memorySessions) app.PasswordResets {
	return app.PasswordResets{
		Members: f.store, Mail: f.mail, Hasher: prefixHasher{}, Sessions: sessions,
		BrandName: f.signUps.BrandName, BaseURI: f.signUps.BaseURI, Now: f.signUps.Now, Random: f.signUps.Random,
	}
}

// Verifies: DR-0442, DR-0443, DR-0444, DR-0512
func TestAResetRequestForAMemberSendsTheResetEmailAndDoesNotChangeThePassword(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "Name@Example.test", password)

	require.NoError(t, f.resets(&memorySessions{}).Request(t.Context(), "name@example.test"))

	require.Len(t, f.mail.sent, 1)
	assert.Equal(t, "Name@Example.test", f.mail.sent[0].to, "the email goes to the address of the member")
	assert.Equal(t, "Reset your password for Sorrel", f.mail.sent[0].email.Subject)
	require.Len(t, f.store.resets, 1)
	assert.Equal(t, member.ID, f.store.resets[0].MemberID)
	assert.Equal(t, f.now.Add(30*time.Minute), f.store.resets[0].ExpiresAt)
	assert.Equal(t, member.PasswordHash, f.store.members[member.Email.Key].PasswordHash)
}

// Verifies: DR-0441, DR-0442
func TestAResetRequestForAnAddressWithNoMemberSendsNoEmail(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.resets(&memorySessions{}).Request(t.Context(), "nobody@example.test"))

	assert.Empty(t, f.mail.sent)
	assert.Empty(t, f.store.resets)
}

func TestAResetRequestWithAnAddressThatIsNotValidIsAFieldError(t *testing.T) {
	f := newFixture()

	err := f.resets(&memorySessions{}).Request(t.Context(), "not an address")

	validation, ok := errors.AsType[domain.ValidationError](err)
	require.True(t, ok, err)
	assert.Equal(t, "email", validation.Errors[0].Field)
}

// Verifies: DR-0514
func TestAResetRequestWhoseEmailFailsKeepsTheResetAndGivesErrMailNotSent(t *testing.T) {
	f := newFixture()
	f.addMember(t, "name@example.test", password)
	f.mail.fail = true

	err := f.resets(&memorySessions{}).Request(t.Context(), "name@example.test")

	require.ErrorIs(t, err, app.ErrMailNotSent)
	assert.Len(t, f.store.resets, 1)
}

// Verifies: DR-0446, DR-0448, DR-0513
func TestAResetChangesThePasswordEndsEachSessionOfTheMemberAndSendsTheEmailForAChangedPassword(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)
	sessions := &memorySessions{}
	resets := f.resets(sessions)
	require.NoError(t, resets.Request(t.Context(), "name@example.test"))

	require.NoError(t, resets.Reset(t.Context(), app.Verification{Token: f.tokenOf(t), Password: newPassword}))

	assert.Equal(t, "hash:"+newPassword, f.store.members[member.Email.Key].PasswordHash)
	assert.Equal(t, []int64{member.ID}, sessions.ended)
	require.Len(t, f.mail.sent, 2)
	assert.Equal(t, "Your Sorrel password changed", f.mail.sent[1].email.Subject)
}

// Verifies: DR-0445, DR-0449
func TestAResetLinkWorksOneTimeAndANewRequestEndsTheEarlierLink(t *testing.T) {
	f := newFixture()
	f.addMember(t, "name@example.test", password)
	resets := f.resets(&memorySessions{})
	require.NoError(t, resets.Request(t.Context(), "name@example.test"))
	first := f.tokenOf(t)
	require.NoError(t, resets.Request(t.Context(), "name@example.test"))
	second := f.tokenOf(t)

	err := resets.Reset(t.Context(), app.Verification{Token: first, Password: newPassword})
	require.ErrorIs(t, err, app.ErrLinkNotValid)

	require.NoError(t, resets.Reset(t.Context(), app.Verification{Token: second, Password: newPassword}))

	err = resets.Reset(t.Context(), app.Verification{Token: second, Password: newPassword + " again"})
	require.ErrorIs(t, err, app.ErrLinkNotValid)
}

// Verifies: DR-0449
func TestAResetWithATokenThatIsNotValidGivesErrLinkNotValid(t *testing.T) {
	f := newFixture()

	for _, token := range []string{"", "not a token", domain.NewToken([domain.TokenBytes]byte{9}).Value} {
		err := f.resets(&memorySessions{}).Reset(t.Context(), app.Verification{Token: token, Password: newPassword})

		require.ErrorIs(t, err, app.ErrLinkNotValid, token)
	}
}

// Verifies: DR-0446
func TestAResetWithAPasswordThatBreaksTheRulesKeepsTheLinkAndThePassword(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)
	resets := f.resets(&memorySessions{})
	require.NoError(t, resets.Request(t.Context(), "name@example.test"))

	err := resets.Reset(t.Context(), app.Verification{Token: f.tokenOf(t), Password: "short"})

	_, ok := errors.AsType[domain.ValidationError](err)
	require.True(t, ok, err)
	assert.Equal(t, member.PasswordHash, f.store.members[member.Email.Key].PasswordHash)
	assert.Len(t, f.store.resets, 1)
}

// Verifies: DR-0514
func TestAResetWhoseEmailFailsChangesThePasswordAndGivesErrMailNotSent(t *testing.T) {
	f := newFixture()
	member := f.addMember(t, "name@example.test", password)
	sessions := &memorySessions{}
	resets := f.resets(sessions)
	require.NoError(t, resets.Request(t.Context(), "name@example.test"))

	f.mail.fail = true

	err := resets.Reset(t.Context(), app.Verification{Token: f.tokenOf(t), Password: newPassword})

	require.ErrorIs(t, err, app.ErrMailNotSent)
	assert.Equal(t, "hash:"+newPassword, f.store.members[member.Email.Key].PasswordHash)
	assert.Equal(t, []int64{member.ID}, sessions.ended)
}
