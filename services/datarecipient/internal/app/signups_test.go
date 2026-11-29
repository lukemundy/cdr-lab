package app_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// memoryStore has the rules of the PostgreSQL store, for one goroutine.
type memoryStore struct {
	members map[string]domain.Member
	pending []domain.PendingSignUp
	resets  []domain.PasswordReset
	// signIns has the time of the last sign-in of each member.
	signIns map[int64]time.Time
}

func (m *memoryStore) HasMember(_ context.Context, key string) (bool, error) {
	_, ok := m.members[key]

	return ok, nil
}

func (m *memoryStore) AddPendingSignUp(_ context.Context, p domain.PendingSignUp) error {
	m.pending = append(m.pending, p)

	return nil
}

func (m *memoryStore) DeletePendingSignUp(_ context.Context, hash [sha256.Size]byte) error {
	var kept []domain.PendingSignUp

	for _, p := range m.pending {
		if p.TokenHash != hash {
			kept = append(kept, p)
		}
	}

	m.pending = kept

	return nil
}

func (m *memoryStore) PendingSignUp(
	_ context.Context, hash [sha256.Size]byte, now time.Time,
) (domain.PendingSignUp, bool, error) {
	for _, p := range m.pending {
		if p.TokenHash == hash && p.ExpiresAt.After(now) {
			return p, true, nil
		}
	}

	return domain.PendingSignUp{}, false, nil
}

func (m *memoryStore) AddMember(
	ctx context.Context,
	member domain.Member,
	hash [sha256.Size]byte,
	now time.Time,
) error {
	if _, ok, _ := m.PendingSignUp(ctx, hash, now); !ok {
		return app.ErrLinkNotValid
	}

	if _, ok := m.members[member.Email.Key]; ok {
		return app.ErrMemberExists
	}

	member.ID = int64(len(m.members) + 1)
	m.members[member.Email.Key] = member

	var kept []domain.PendingSignUp

	for _, p := range m.pending {
		if p.Email.Key != member.Email.Key {
			kept = append(kept, p)
		}
	}

	m.pending = kept

	return nil
}

func (m *memoryStore) DeleteEndedSignUps(_ context.Context, now time.Time) (int64, error) {
	var kept []domain.PendingSignUp

	for _, p := range m.pending {
		if p.ExpiresAt.After(now) {
			kept = append(kept, p)
		}
	}

	deleted := int64(len(m.pending) - len(kept))
	m.pending = kept

	return deleted, nil
}

type sent struct {
	to    string
	email domain.Email
}

type memoryMail struct {
	sent []sent
	fail bool
	// atSend is called before each send, for example to look at the store at the time of the send.
	atSend func()
}

func (m *memoryMail) Send(_ context.Context, to string, email domain.Email) error {
	if m.atSend != nil {
		m.atSend()
	}

	if m.fail {
		return errors.New("550 mailbox " + to + " is not available")
	}

	m.sent = append(m.sent, sent{to: to, email: email})

	return nil
}

// prefixHasher is not a password hash: it keeps the tests fast and shows the password that it got.
type prefixHasher struct {
	// verified has the hash of each Verify call.
	verified *[]string
}

func (prefixHasher) Hash(password string) (string, error) { return "hash:" + password, nil }

func (h prefixHasher) Verify(hash, password string) (bool, error) {
	if h.verified != nil {
		*h.verified = append(*h.verified, hash)
	}

	return hash == "hash:"+password, nil
}

type fixture struct {
	store   *memoryStore
	mail    *memoryMail
	signUps app.SignUps
	now     time.Time
}

func newFixture() *fixture {
	f := &fixture{
		store: &memoryStore{members: map[string]domain.Member{}, signIns: map[int64]time.Time{}},
		mail:  &memoryMail{},
		now:   time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC),
	}

	counter := byte(0)
	f.signUps = app.SignUps{
		Members: f.store, Mail: f.mail, Hasher: prefixHasher{},
		BrandName: "Sorrel", BaseURI: "https://localhost:8585",
		Now: func() time.Time { return f.now },
		Random: func(b []byte) {
			counter++
			for i := range b {
				b[i] = counter
			}
		},
	}

	return f
}

const password = "correct horse battery staple"

// tokenOf gives the token of the link of the last email.
func (f *fixture) tokenOf(t *testing.T) string {
	t.Helper()
	require.NotEmpty(t, f.mail.sent)

	_, token, ok := strings.Cut(f.mail.sent[len(f.mail.sent)-1].email.Button.URL, "#token=")
	require.True(t, ok)

	return token
}

// Verifies: DR-0308, DR-0310
func TestASignUpForANewAddressKeepsAPendingSignUpWithNoPasswordAndSendsTheVerificationEmail(t *testing.T) {
	f := newFixture()

	require.NoError(t, f.signUps.SignUp(t.Context(), "Name@Example.test"))

	require.Len(t, f.store.pending, 1)
	assert.Equal(t, "name@example.test", f.store.pending[0].Email.Key)
	assert.Empty(t, f.store.members, "a pending sign-up is not a member")
	require.Len(t, f.mail.sent, 1)
	assert.Equal(t, "Name@Example.test", f.mail.sent[0].to)
	assert.Equal(t, "Confirm your email address", f.mail.sent[0].email.Heading)
}

// Verifies: DR-0307, DR-0309
func TestASignUpForTheAddressOfAMemberKeepsNothingAndSendsTheMemberEmail(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))
	require.NoError(t, f.signUps.Verify(t.Context(), app.Verification{Token: f.tokenOf(t), Password: password}))

	err := f.signUps.SignUp(t.Context(), "NAME@example.test")

	require.NoError(t, err, "the result is the same as for a new address")
	assert.Empty(t, f.store.pending)
	assert.Equal(t, "You already have a membership", f.mail.sent[len(f.mail.sent)-1].email.Heading)
}

// Verifies: DR-0346
func TestASignUpKeepsThePendingSignUpBeforeItSendsTheEmail(t *testing.T) {
	f := newFixture()
	pendingAtSend := -1
	f.mail.atSend = func() { pendingAtSend = len(f.store.pending) }

	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))

	assert.Equal(t, 1, pendingAtSend, "the link of the email works when the email arrives")
}

// Verifies: DR-0346
func TestTheLinkOfASignUpWorksAlsoWhenTheConsumerLeavesAfterTheSend(t *testing.T) {
	f := newFixture()
	ctx, cancel := context.WithCancel(t.Context())
	f.mail.atSend = cancel

	require.NoError(t, f.signUps.SignUp(ctx, "name@example.test"))

	link := f.mail.sent[0].email.Button.URL
	_, token, ok := strings.Cut(link, "#token=")
	require.True(t, ok, link)
	require.NoError(t, f.signUps.Verify(t.Context(), app.Verification{
		Token: token, Password: "a quiet orange kayak on the river",
	}))
}

// Verifies: DR-0502
func TestASignUpWhoseEmailIsNotSentKeepsNoPendingSignUp(t *testing.T) {
	f := newFixture()
	f.mail.fail = true

	err := f.signUps.SignUp(t.Context(), "name@example.test")

	require.ErrorIs(t, err, app.ErrMailNotSent)
	assert.Empty(t, f.store.pending)
}

// Verifies: DR-0305
func TestASignUpWithAnAddressThatIsNotValidIsRefused(t *testing.T) {
	f := newFixture()

	err := f.signUps.SignUp(t.Context(), "name")

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)
	assert.Equal(t, "email", validation.Errors[0].Field)
	assert.Empty(t, f.mail.sent)
}

// Verifies: DR-0334, DR-0318
func TestAValidLinkWithAPasswordThatObeysTheRulesMakesTheMember(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))

	require.NoError(t, f.signUps.Verify(t.Context(), app.Verification{Token: f.tokenOf(t), Password: password}))

	member := f.store.members["name@example.test"]
	assert.Equal(t, "hash:"+password, member.PasswordHash, "the store gets only the hash")
}

// Verifies: DR-0311, DR-0335
func TestOfTwoPendingSignUpsOnlyTheSubmittedLinkMakesTheMemberAndTheOtherLinkStops(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))
	first := f.tokenOf(t)
	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))
	second := f.tokenOf(t)
	require.NotEqual(t, first, second, "each pending sign-up has its own link")

	require.NoError(
		t,
		f.signUps.Verify(t.Context(), app.Verification{Token: second, Password: "the password of the second link"}),
	)

	assert.Equal(t, "hash:the password of the second link", f.store.members["name@example.test"].PasswordHash)
	require.ErrorIs(
		t,
		f.signUps.Verify(t.Context(), app.Verification{Token: first, Password: password}),
		app.ErrLinkNotValid,
	)
	assert.Equal(t, "hash:the password of the second link", f.store.members["name@example.test"].PasswordHash)
}

// Verifies: DR-0332, DR-0337
func TestALinkThatIsNotValidHasExpiredOrWasUsedGivesOneError(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "used@example.test"))
	used := f.tokenOf(t)
	require.NoError(t, f.signUps.Verify(t.Context(), app.Verification{Token: used, Password: password}))

	require.NoError(t, f.signUps.SignUp(t.Context(), "expired@example.test"))
	expired := f.tokenOf(t)
	f.now = f.now.Add(24 * time.Hour)

	for name, token := range map[string]string{
		"not valid": "not-a-token", "unknown": domain.NewToken([domain.TokenBytes]byte{99}).Value,
		"expired": expired, "used": used,
	} {
		assert.ErrorIs(
			t,
			f.signUps.Verify(t.Context(), app.Verification{Token: token, Password: password}),
			app.ErrLinkNotValid,
			name,
		)
	}
}

// Verifies: DR-0315
func TestAPasswordThatBreaksARuleIsRefusedAndTheLinkStaysValid(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "name@example.test"))
	token := f.tokenOf(t)

	err := f.signUps.Verify(t.Context(), app.Verification{Token: token, Password: "name@example.test"})

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)
	assert.Equal(t, "password", validation.Errors[0].Field)
	require.NoError(t, f.signUps.Verify(t.Context(), app.Verification{Token: token, Password: password}))
}

// Verifies: DR-0338
func TestTheEndedPendingSignUpsAreDeleted(t *testing.T) {
	f := newFixture()
	require.NoError(t, f.signUps.SignUp(t.Context(), "old@example.test"))
	f.now = f.now.Add(23 * time.Hour)
	require.NoError(t, f.signUps.SignUp(t.Context(), "new@example.test"))
	f.now = f.now.Add(time.Hour)

	deleted, err := f.signUps.DeleteEndedSignUps(t.Context())

	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)
	require.Len(t, f.store.pending, 1)
	assert.Equal(t, "new@example.test", f.store.pending[0].Email.Key)
}
