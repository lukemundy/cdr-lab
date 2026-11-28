package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-0304, DR-0305
func TestAnEmailAddressIsAnAddrSpecWithADomain(t *testing.T) {
	for _, address := range []string{"name@example.test", "first.last+tag@sub.example.com", "o'neil@example.org"} {
		got, err := domain.ParseEmailAddress(address)

		require.NoError(t, err, address)
		assert.Equal(t, address, got.Address)
	}

	for _, address := range []string{
		"", "name", "name@", "@example.test", "Name <name@example.test>", "name@example.test, other@example.test",
		" name@example.test", "name@example.test ", "name@exa mple.test",
	} {
		_, err := domain.ParseEmailAddress(address)

		require.EqualError(t, err, "Enter an email address in the format name@example.test", address)
	}
}

// Verifies: DR-0305
func TestAnEmailAddressHas254CharactersAtMost(t *testing.T) {
	domainPart := "@" + strings.Repeat("a", 60) + "." + strings.Repeat("b", 60) + "." + strings.Repeat("c", 60) + ".test"
	local := strings.Repeat("x", 254-len(domainPart))

	_, err := domain.ParseEmailAddress(local + domainPart)
	require.NoError(t, err)

	_, err = domain.ParseEmailAddress("x" + local + domainPart)
	require.EqualError(t, err, "Enter an email address of 254 characters or less")
}

// Verifies: DR-0306
func TestTwoAddressesThatAreDifferentOnlyInCaseHaveOneKey(t *testing.T) {
	upper, err := domain.ParseEmailAddress("Name@Example.test")
	require.NoError(t, err)

	lower, err := domain.ParseEmailAddress("name@example.test")
	require.NoError(t, err)

	assert.Equal(t, lower.Key, upper.Key)
	assert.Equal(t, "name@example.test", upper.Key)
	assert.Equal(t, "Name@Example.test", upper.Address, "the address keeps the case that the consumer gave")
}
