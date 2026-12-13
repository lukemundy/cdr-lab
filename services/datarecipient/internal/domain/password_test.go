package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func passwordContext(t *testing.T) domain.PasswordContext {
	t.Helper()

	address, err := domain.ParseEmailAddress("Correct.Horse.Battery@example.test")
	require.NoError(t, err)

	return domain.PasswordContext{BrandName: "Sorrel Budgeting App", Email: address}
}

func refusal(t *testing.T, err error) string {
	t.Helper()

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)
	require.Len(t, validation.Errors, 1)
	assert.Equal(t, "password", validation.Errors[0].Field)

	return validation.Errors[0].Detail
}

// Verifies: DR-0312, DR-0314
func TestAPasswordHas15To128Characters(t *testing.T) {
	for _, password := range []string{strings.Repeat("ab", 7) + "c", strings.Repeat("ab", 64)} {
		_, err := domain.CheckPassword(password, passwordContext(t))
		require.NoError(t, err, "no digit and no symbol is necessary")
	}

	_, err := domain.CheckPassword(strings.Repeat("ab", 7), passwordContext(t))
	assert.Equal(t, "Enter a password with at least 15 characters", refusal(t, err))

	_, err = domain.CheckPassword(strings.Repeat("ab", 64)+"c", passwordContext(t))
	assert.Equal(t, "Enter a password with no more than 128 characters", refusal(t, err))

	_, err = domain.CheckPassword("", passwordContext(t))
	assert.Equal(t, "Enter a password", refusal(t, err))
}

// Each code point is one character after NFC: "é" as e and a combining acute accent is one character.
// Verifies: DR-0312
func TestTheLengthCountsTheCodePointsAfterNFC(t *testing.T) {
	decomposed := strings.Repeat("ae\u0301", 7) + "b"

	got, err := domain.CheckPassword(decomposed, passwordContext(t))
	require.NoError(t, err)
	assert.Equal(t, strings.Repeat("a\u00e9", 7)+"b", got, "the password is in NFC")

	_, err = domain.CheckPassword(strings.Repeat("ae\u0301", 7), passwordContext(t))
	assert.Equal(t, "Enter a password with at least 15 characters", refusal(t, err))
}

// Verifies: DR-0313
func TestAPasswordKeepsEachCharacterAndEachSpace(t *testing.T) {
	value := "  a horse 🐴 battery staple  "

	got, err := domain.CheckPassword(value, passwordContext(t))

	require.NoError(t, err)
	assert.Equal(t, value, got)
}

// Verifies: DR-0315, DR-0316, DR-0317
func TestACommonPasswordIsRefused(t *testing.T) {
	for _, password := range []string{"123456789987654321", "1QAZ2WSX3EDC4RFV"} {
		_, err := domain.CheckPassword(password, passwordContext(t))

		assert.Equal(t, "This password is too common. Choose a different password", refusal(t, err), password)
	}
}

// Verifies: DR-0315, DR-0317
func TestTheBrandNameTheEmailAddressAndItsLocalPartAreRefused(t *testing.T) {
	_, err := domain.CheckPassword("SORREL budgeting app", passwordContext(t))
	assert.Equal(t, "This password is the name of Sorrel Budgeting App. Choose a different password", refusal(t, err))

	for _, password := range []string{"correct.horse.battery@EXAMPLE.test", "Correct.Horse.Battery"} {
		_, err := domain.CheckPassword(password, passwordContext(t))
		assert.Equal(t, "This password is your email address or part of it. Choose a different password",
			refusal(t, err), password)
	}
}

// Verifies: DR-0315, DR-0317
func TestAPasswordThatRepeatsOneCharacterIsRefused(t *testing.T) {
	for _, password := range []string{strings.Repeat("a", 15), strings.Repeat("🐴", 20)} {
		_, err := domain.CheckPassword(password, passwordContext(t))

		assert.Equal(t, "This password repeats one character. Choose a different password", refusal(t, err))
	}
}

// Verifies: DR-0316
func TestTheBlocklistHasAtLeast10000PasswordsOf15CharactersOrMore(t *testing.T) {
	entries := domain.Blocklist()

	assert.GreaterOrEqual(t, len(entries), 10_000)

	for _, entry := range entries {
		count := len([]rune(entry))
		require.True(t, count >= 15 && count <= 128, entry)
		require.Equal(t, strings.ToLower(entry), entry)
	}
}
