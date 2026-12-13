package smtpmail_test

import (
	"flag"
	stdhtml "html"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/brands"
	recipientbranddir "github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/branddir"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/smtpmail"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Golden files: the test writes the HTML part of each preset brand's emails to testdata, and fails when the output
// differs from the file. Run the test with -update to rewrite the files, and review the change in the diff. The browser
// tests of the design system (web/packages/ui/src/recipient-email.test.ts) check the accessibility of these emails.
var update = flag.Bool("update", false, "write the golden files in testdata")

var sorrel = smtpmail.Brand{Name: "Sorrel", Logo: emailtest.PNG(480, 96), Header: "#2d4a3e", HeaderText: "#ffffff"}

var (
	token       = domain.NewToken([domain.TokenBytes]byte{7})
	sorrelLinks = domain.EmailContext{BrandName: "Sorrel", BaseURI: "https://localhost:8585"}
)

func send(t *testing.T, brand smtpmail.Brand, message domain.Email) emailtest.Email {
	t.Helper()

	server := emailtest.NewServer(t)
	mailer, err := smtpmail.New(email.Settings{SMTPAddress: server.Address, From: "no-reply@sorrel.test"}, brand)
	require.NoError(t, err)
	require.NoError(t, mailer.Send(t.Context(), "name@example.test", message))

	return emailtest.Parse(t, <-server.Messages)
}

func emails() map[string]domain.Email {
	return map[string]domain.Email{
		"verification": sorrelLinks.VerificationEmail(token),
		"member":       sorrelLinks.MemberEmail(),
	}
}

// Verifies: DR-0501
func TestTheEmailIsFromTheBrandNameAtTheAddressOfMailFrom(t *testing.T) {
	e := send(t, sorrel, emails()["verification"])

	assert.Equal(t, `"Sorrel" <no-reply@sorrel.test>`, e.Header.Get("From"))
	assert.Equal(t, "Confirm your email address for Sorrel", e.Header.Get("Subject"))
}

// Verifies: DR-0505, DR-0506
func TestBothPartsGiveTheSameInformationWithThePasswordAndDemonstrationStatementsAtTheEnd(t *testing.T) {
	message := emails()["member"]
	e := send(t, sorrel, message)

	statements := domain.PasswordStatement("Sorrel") + "\r\n\r\n" + domain.DemonstrationStatement("Sorrel") + "\r\n"
	assert.True(t, strings.HasSuffix(e.Text, statements), e.Text)

	for _, value := range append([]string{
		message.Heading, message.Button.URL, message.Links[0].URL,
		domain.PasswordStatement("Sorrel"), domain.DemonstrationStatement("Sorrel"),
	}, message.Paragraphs...) {
		assert.Contains(t, e.Text, value)
		assert.Contains(t, e.HTML, stdhtml.EscapeString(value))
	}
}

// Verifies: DR-0504, DR-0515
func TestTheHeaderHasTheLogoOnTheHeaderColourAndTheBodyHasTheLabColours(t *testing.T) {
	e := send(t, sorrel, emails()["verification"])

	assert.Contains(t, e.HTML, "background-color:#2d4a3e;color:#ffffff")
	assert.Contains(t, e.HTML, `<img src="cid:logo@sorrel.test" alt="Sorrel" width="240" height="48"`)
	assert.Contains(t, e.HTML, "background-color:"+email.Lab.Surface)
	assert.Contains(t, e.HTML, "background-color:"+email.Lab.Page)
}

// Verifies: DR-0517
func TestTheHTMLPartHasNoColourSchemeAndNoDarkModeStyles(t *testing.T) {
	for name, message := range emails() {
		html := send(t, sorrel, message).HTML

		assert.NotContains(t, html, "color-scheme", name)
		assert.NotContains(t, html, "prefers-color-scheme", name)
		assert.NotContains(t, html, "<style", name)
	}
}

func TestTheBrandNameAndTheContentAreEscapedInTheHTMLPart(t *testing.T) {
	brand := sorrel
	brand.Name = "Sorrel <Test> & Co"
	message := emails()["member"]
	message.Paragraphs = []string{"<b>bold</b>"}

	html := send(t, brand, message).HTML

	assert.Contains(t, html, `alt="Sorrel &lt;Test&gt; &amp; Co"`)
	assert.Contains(t, html, "&lt;b&gt;bold&lt;/b&gt;")
	assert.NotContains(t, html, "<b>")
}

// ninetyDayItems has a consent that the bank ended, so that the golden file shows each sentence.
var ninetyDayItems = []domain.NinetyDayItem{
	{BankName: "Wattle Bank", ExpiresAt: time.Date(2027, 11, 29, 8, 0, 0, 0, time.UTC)},
	{BankName: "Redgum Bank", ExpiresAt: time.Date(2027, 2, 27, 8, 0, 0, 0, time.UTC), CollectionEnded: true},
}

func TestEachEmailOfEachPresetBrandIsTheGoldenFile(t *testing.T) {
	var names []string

	for _, preset := range brands.Names() {
		dir, err := brands.Preset(preset)
		require.NoError(t, err)

		brand, err := recipientbranddir.Load(dir)
		require.NoError(t, err)

		header, text := smtpmail.HeaderColours(brand.Colours)
		mailBrand := smtpmail.Brand{Name: brand.Name, Logo: brand.LogoPNG, Header: header, HeaderText: text}
		assert.Regexp(t, `^#[0-9a-f]{6}$`, header)
		assert.Regexp(t, `^#[0-9a-f]{6}$`, text)

		links := domain.EmailContext{
			BrandName: brand.Name, BaseURI: sorrelLinks.BaseURI, AccreditationNumber: "ADR-000123",
			ContactAddress: "cdr@" + preset + ".test",
		}
		for kind, message := range map[string]domain.Email{
			"verification":       links.VerificationEmail(token),
			"member":             links.MemberEmail(),
			"receipt-consent":    links.ReceiptEmail(receipt(domain.ReceiptOfConsent)),
			"receipt-withdrawal": links.ReceiptEmail(receipt(domain.ReceiptOfWithdrawal)),
			"ninety-day":         links.NinetyDayEmail(ninetyDayItems),
		} {
			name := preset + "-" + kind + ".html"
			names = append(names, name)

			t.Run(name, func(t *testing.T) { golden(t, name, send(t, mailBrand, message).HTML) })
		}
	}

	noStaleGoldenFiles(t, names)
}

func golden(t *testing.T, name, got string) {
	t.Helper()

	path := filepath.Join("testdata", "emails", name)

	if *update {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o600))

		return
	}

	want, err := fs.ReadFile(os.DirFS("testdata/emails"), name)
	require.NoError(t, err, "run the test with -update to write the golden file")
	assert.Equal(t, string(want), got, "run the test with -update, and review the change")
}

// noStaleGoldenFiles fails for a golden file that no test writes. -update removes it.
func noStaleGoldenFiles(t *testing.T, names []string) {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join("testdata", "emails"))
	if *update && os.IsNotExist(err) {
		return
	}

	require.NoError(t, err)

	for _, entry := range entries {
		if slices.Contains(names, entry.Name()) {
			continue
		}

		if *update {
			require.NoError(t, os.Remove(filepath.Join("testdata", "emails", entry.Name())))
			continue
		}

		t.Errorf("testdata/emails/%s is a golden file that no test writes: run the test with -update", entry.Name())
	}
}
