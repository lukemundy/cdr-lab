package smtpmail_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/domain"
)

var coastal = smtpmail.Brand{
	Name: "Coastal Bank",
	Logo: emailtest.PNG(480, 96),
	Colours: smtpmail.Colours{
		Brand: "#1d4ed8", Page: "#f5f5f5", Surface: "#ffffff", Border: "#d4d4d4",
		Text: "#1a1a1a", Heading: "#0a0a0a", Muted: "#525252",
	},
}

var otpEmail = domain.Email{
	Subject:    "Your one-time password",
	Heading:    "Your one-time password is 042137.",
	Paragraphs: []string{"It is valid for 5 minutes.", "Budget App does not need your password."},
}

func newMailer(t *testing.T, address string, brand smtpmail.Brand) smtpmail.Mailer {
	t.Helper()

	mailer, err := smtpmail.New(address, "no-reply@bank.test", brand)
	require.NoError(t, err)

	return mailer
}

func send(t *testing.T, brand smtpmail.Brand, message domain.Email) emailtest.Email {
	t.Helper()

	server := emailtest.NewServer(t)
	require.NoError(t, newMailer(t, server.Address, brand).Send(t.Context(), "alex@example.com", message))

	return emailtest.Parse(t, <-server.Messages)
}

// Verifies: DH-1262
func TestAnEmailGoesToTheSMTPServerFromTheBrandNameWithItsRecipientAndSubject(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.Equal(t, "no-reply@bank.test", e.From)
	assert.Equal(t, "alex@example.com", e.To)
	assert.Equal(t, `"Coastal Bank" <no-reply@bank.test>`, e.Header.Get("From"))
	assert.Equal(t, "alex@example.com", e.Header.Get("To"))
	assert.Equal(t, "Your one-time password", e.Header.Get("Subject"))
	assert.Equal(t, "1.0", e.Header.Get("MIME-Version"))
	assert.NotEmpty(t, e.Header.Get("Date"))
}

// Verifies: DH-1257
func TestTheTextPartGivesTheHeadingTheParagraphsAndTheDemonstrationNotice(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.Equal(t, "Your one-time password is 042137.\r\n\r\n"+
		"It is valid for 5 minutes.\r\n\r\n"+
		"Budget App does not need your password.\r\n\r\n"+
		domain.DemonstrationNotice("Coastal Bank")+"\r\n", e.Text)
}

// Verifies: DH-1247
func TestTheHTMLPartGivesTheSameInformationAsTheTextPart(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.Contains(t, e.HTML, "<h1")
	assert.Contains(t, e.HTML, ">Your one-time password is 042137.</h1>")
	assert.Contains(t, e.HTML, ">It is valid for 5 minutes.</p>")
	assert.Contains(t, e.HTML, ">Budget App does not need your password.</p>")
	assert.Contains(t, e.HTML, ">"+domain.DemonstrationNotice("Coastal Bank")+"</p>")
	assert.Contains(t, e.HTML, "<title>Your one-time password</title>")
	assert.Contains(t, e.HTML, `<html lang="en-AU">`)
}

// Verifies: DH-1252
func TestTheHTMLPartShowsTheLogoOfTheBrandFromAPartOfTheEmail(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.Equal(t, coastal.Logo, e.Logo)
	assert.Equal(t, "image/png", e.LogoHeader.Get("Content-Type"))
	assert.Equal(t, "<logo@bank.test>", e.LogoHeader.Get("Content-Id"))
	assert.Contains(t, e.Related, `type="text/html"`)
	assert.Contains(t, e.HTML, `<img src="cid:logo@bank.test" alt="Coastal Bank" width="240" height="48"`)
	assert.Contains(t, e.HTML, "background-color:#1d4ed8")
}

// The email refers to no other document and loads no content from a different location.
// Verifies: DH-1251, DH-1256
func TestTheHTMLPartHasNoLinkAndNoRemoteContent(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.NotContains(t, e.HTML, "<a ")
	assert.NotContains(t, e.HTML, "http:")
	assert.NotContains(t, e.HTML, "https:")
	assert.NotContains(t, e.HTML, "<style")
	assert.NotContains(t, e.HTML, "<link")
	assert.NotContains(t, e.HTML, "<script")
}

// Verifies: DH-1259
func TestEachLayoutTableOfTheHTMLPartHasThePresentationRole(t *testing.T) {
	e := send(t, coastal, otpEmail)

	assert.Positive(t, strings.Count(e.HTML, "<table"))
	assert.Equal(t, strings.Count(e.HTML, "<table"), strings.Count(e.HTML, `<table role="presentation"`))
}

func TestTheBrandNameAndTheContentAreEscapedInTheHTMLPart(t *testing.T) {
	brand := coastal
	brand.Name = "Coastal <Test> & Bank"
	message := otpEmail
	message.Paragraphs = []string{"<b>bold</b>"}

	e := send(t, brand, message)

	assert.Contains(t, e.HTML, `alt="Coastal &lt;Test&gt; &amp; Bank"`)
	assert.Contains(t, e.HTML, "&lt;b&gt;bold&lt;/b&gt;")
	assert.NotContains(t, e.HTML, "<b>")
}

var roles = map[string]string{
	"brand": "#2c3036", "page": "#16181b", "surface": "#1e2125", "border": "#373b41",
	"fg": "#e6e8ea", "heading": "#f6f7f8", "fg-muted": "#a7adb4",
}

func TestTheColoursOfALightBrandAreTheColoursOfTheBrand(t *testing.T) {
	assert.Equal(t, smtpmail.Colours{
		Brand: "#2c3036", Page: "#16181b", Surface: "#1e2125", Border: "#373b41",
		Text: "#e6e8ea", Heading: "#f6f7f8", Muted: "#a7adb4",
	}, smtpmail.RoleColours(roles, false))
}

// Verifies: DH-1261
func TestTheBodyOfAnEmailOfADarkBrandHasTheColoursOfTheLabBrand(t *testing.T) {
	assert.Equal(t, smtpmail.Colours{
		Brand: "#2c3036", Page: email.Lab.Page, Surface: email.Lab.Surface, Border: email.Lab.Border,
		Text: email.Lab.Text, Heading: email.Lab.Heading, Muted: email.Lab.Muted,
	}, smtpmail.RoleColours(roles, true))
}
