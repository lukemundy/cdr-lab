package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const baseURI = "https://localhost:8585"

var token = domain.NewToken([domain.TokenBytes]byte{7})

// Verifies: DR-0330, DR-0510
func TestTheVerificationEmailHasTheLinkAndItsTimeAndSaysThatTheConsumerCanIgnoreIt(t *testing.T) {
	email := domain.VerificationEmail("Sorrel", baseURI, token)

	assert.Equal(t, "https://localhost:8585/verify-email#token="+token.Value, email.Button.URL)
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "valid for 24 hours")
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "you can ignore this email")
}

// Verifies: DR-0511
func TestTheEmailForAnAddressWithAMemberLinksToTheSignInAndTheResetRequest(t *testing.T) {
	email := domain.MemberEmail("Sorrel", baseURI)

	assert.Contains(t, email.Paragraphs[0], "Someone tried to sign up for Sorrel with this email address.")
	assert.Equal(t, domain.Link{Text: "Sign in", URL: "https://localhost:8585/sign-in"}, email.Button)
	assert.Equal(t, []domain.Link{{Text: "Reset your password", URL: "https://localhost:8585/reset-password"}},
		email.Links)
}

// Verifies: DR-0508, DR-0509
func TestEachLinkStartsWithTheBaseURIAndNoSubjectHasALinkOrAToken(t *testing.T) {
	for _, email := range []domain.Email{
		domain.VerificationEmail("Sorrel", baseURI, token), domain.MemberEmail("Sorrel", baseURI),
	} {
		for _, link := range append([]domain.Link{email.Button}, email.Links...) {
			assert.True(t, strings.HasPrefix(link.URL, baseURI+"/"), link.URL)
		}

		assert.NotContains(t, email.Subject, token.Value)
		assert.NotContains(t, email.Subject, "http")
	}
}
