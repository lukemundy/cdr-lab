package domain_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const baseURI = "https://localhost:8585"

var (
	token  = domain.NewToken([domain.TokenBytes]byte{7})
	sorrel = domain.EmailContext{BrandName: "Sorrel", BaseURI: baseURI}
)

// Verifies: DR-0330, DR-0510
func TestTheVerificationEmailHasTheLinkAndItsTimeAndSaysThatTheConsumerCanIgnoreIt(t *testing.T) {
	email := sorrel.VerificationEmail(token)

	assert.Equal(t, "https://localhost:8585/verify-email#token="+token.Value, email.Button.URL)
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "valid for 24 hours")
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "you can ignore this email")
}

// Verifies: DR-0511
func TestTheEmailForAnAddressWithAMemberLinksToTheSignInAndTheResetRequest(t *testing.T) {
	email := sorrel.MemberEmail()

	assert.Contains(t, email.Paragraphs[0], "Someone tried to sign up for Sorrel with this email address.")
	assert.Equal(t, domain.Link{Text: "Sign in", URL: "https://localhost:8585/sign-in"}, email.Button)
	assert.Equal(t, []domain.Link{{Text: "Reset your password", URL: "https://localhost:8585/reset-password"}},
		email.Links)
}

// Verifies: DR-0444, DR-0512
func TestTheResetEmailHasTheLinkAndItsTimeAndSaysThatThePasswordDoesNotChangeWhenTheMemberIgnoresIt(t *testing.T) {
	email := sorrel.ResetEmail(token)

	assert.Equal(t, "https://localhost:8585/new-password#token="+token.Value, email.Button.URL)
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "valid for 30 minutes")
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "Your password does not change.")
}

// Verifies: DR-0513
func TestTheEmailForAChangedPasswordSaysToResetThePasswordWhenTheMemberDidNotChangeIt(t *testing.T) {
	email := sorrel.PasswordChangedEmail()

	assert.Contains(t, strings.Join(email.Paragraphs, " "), "The password of your Sorrel membership changed.")
	assert.Contains(t, strings.Join(email.Paragraphs, " "), "If you did not change it, reset your password now.")
	assert.Equal(
		t,
		domain.Link{Text: "Reset your password", URL: "https://localhost:8585/reset-password"},
		email.Button,
	)
}

// Verifies: DR-0508, DR-0509
func TestEachLinkStartsWithTheBaseURIAndNoSubjectHasALinkOrAToken(t *testing.T) {
	for _, email := range []domain.Email{
		sorrel.VerificationEmail(token), sorrel.MemberEmail(), sorrel.ResetEmail(token), sorrel.PasswordChangedEmail(),
	} {
		for _, link := range append([]domain.Link{email.Button}, email.Links...) {
			assert.True(t, strings.HasPrefix(link.URL, baseURI+"/"), link.URL)
		}

		assert.NotContains(t, email.Subject, token.Value)
		assert.NotContains(t, email.Subject, "http")
	}
}
