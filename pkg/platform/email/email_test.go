package email_test

import (
	"net"
	"net/mail"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
)

var logo = emailtest.PNG(480, 96)

var message = email.Message{
	To:      "alex@example.test",
	Subject: "Your one-time password",
	Text:    "Your one-time password is 042137.\n\nIt is valid for 5 minutes.\n",
	HTML: []byte(
		`<!doctype html><html lang="en-AU"><body><img src="cid:logo@bank.test"><p>042137</p></body></html>`,
	),
}

func newSender(t *testing.T, address, brandName string) email.Sender {
	t.Helper()

	sender, err := email.NewSender(email.Settings{SMTPAddress: address, From: "no-reply@bank.test"}, brandName, logo)
	require.NoError(t, err)

	return sender
}

func send(t *testing.T, brandName string, m email.Message) emailtest.Email {
	t.Helper()

	server := emailtest.NewServer(t)
	require.NoError(t, newSender(t, server.Address, brandName).Send(t.Context(), m))

	return emailtest.Parse(t, <-server.Messages)
}

func TestAnEmailGoesToTheSMTPServerWithItsRecipientAndSubject(t *testing.T) {
	e := send(t, "Coastal Bank", message)

	assert.Equal(t, "no-reply@bank.test", e.From)
	assert.Equal(t, "alex@example.test", e.To)
	assert.Equal(t, "alex@example.test", e.Header.Get("To"))
	assert.Equal(t, "Your one-time password", e.Header.Get("Subject"))
	assert.Equal(t, "1.0", e.Header.Get("MIME-Version"))
	assert.NotEmpty(t, e.Header.Get("Date"))
}

// Verifies: MAIL-0001
func TestTheDisplayNameOfTheSenderIsTheBrandName(t *testing.T) {
	for _, brandName := range []string{"Coastal Bank", `Wattle, "Test" Bank`, "Banque Café"} {
		from, err := mail.ParseAddress(send(t, brandName, message).Header.Get("From"))

		require.NoError(t, err)
		assert.Equal(t, brandName, from.Name)
		assert.Equal(t, "no-reply@bank.test", from.Address)
	}
}

// Verifies: MAIL-0002
func TestABrandNameWithSpecialCharactersIsOneValidFromHeader(t *testing.T) {
	for name, brandName := range map[string]string{
		"specials":       `Wattle, "Test" Bank`,
		"not ASCII":      "Banque Café",
		"line break":     "Wattle Bank\r\nBcc: attacker@example.com",
		"line feed only": "Wattle Bank\nBcc: attacker@example.com",
		"encoded-word":   "=?utf-8?q?Bcc=3A_x?=",
		"angle brackets": "Wattle <attacker@example.com>",
	} {
		t.Run(name, func(t *testing.T) {
			e := send(t, brandName, message)

			headers, _, _ := strings.Cut(e.Raw, "\r\n\r\n")
			assert.NotContains(t, headers, "\r\nBcc:")
			assert.NotContains(t, headers, "\nBcc:")
			assert.Equal(t, 6, strings.Count(headers, "\r\n")+1, "the message has only the headers of the sender")

			from, err := mail.ParseAddress(e.Header.Get("From"))
			require.NoError(t, err)
			assert.Equal(t, "no-reply@bank.test", from.Address)
		})
	}
}

// The brand directory is the only source of the display name of the sender.
// Verifies: MAIL-0003
func TestTheSenderAddressIsAnAddressOnly(t *testing.T) {
	for _, from := range []string{
		"Wattle Bank <no-reply@bank.example>",
		`"Wattle Bank" <no-reply@bank.example>`,
		"<no-reply@bank.example>",
		"no-reply@bank.example (Wattle Bank)",
		"no-reply",
		"a@bank.example, b@bank.example",
	} {
		t.Run(from, func(t *testing.T) {
			t.Setenv("SMTP_ADDRESS", "mail:25")
			t.Setenv("MAIL_FROM", from)

			_, err := email.LoadSettings("customers", "no-reply@bank.test")

			require.EqualError(t, err,
				"MAIL_FROM: give only the sender address, with no display name, for example no-reply@bank.test")
		})
	}
}

// Verifies: MAIL-0008
func TestTheSettingsAreRequired(t *testing.T) {
	t.Setenv("SMTP_ADDRESS", "")
	t.Setenv("MAIL_FROM", "no-reply@bank.test")

	_, err := email.LoadSettings("customers", "no-reply@bank.test")
	require.EqualError(t, err,
		"set SMTP_ADDRESS to the host and port of the SMTP server that takes the emails to customers")

	t.Setenv("SMTP_ADDRESS", "mail:25")
	t.Setenv("MAIL_FROM", "")

	_, err = email.LoadSettings("customers", "no-reply@bank.test")
	require.EqualError(t, err, "set MAIL_FROM to the sender address of the emails to customers")

	t.Setenv("MAIL_FROM", "no-reply@bank.test")

	settings, err := email.LoadSettings("customers", "no-reply@bank.test")
	require.NoError(t, err)
	assert.Equal(t, email.Settings{SMTPAddress: "mail:25", From: "no-reply@bank.test"}, settings)
}

// Verifies: MAIL-0004
func TestTheTextPartIsFirstWithCRLFLineEnds(t *testing.T) {
	e := send(t, "Coastal Bank", message)

	assert.Equal(t, "Your one-time password is 042137.\r\n\r\nIt is valid for 5 minutes.\r\n", e.Text)
	assert.Equal(t, string(message.HTML), e.HTML)
}

// Verifies: MAIL-0005
func TestTheHTMLPartAndTheLogoAreInARelatedBody(t *testing.T) {
	server := emailtest.NewServer(t)
	sender := newSender(t, server.Address, "Coastal Bank")
	require.NoError(t, sender.Send(t.Context(), message))

	e := emailtest.Parse(t, <-server.Messages)

	assert.Equal(t, email.Logo{ID: "logo@bank.test", Width: 240}, sender.Logo())
	assert.Equal(t, logo, e.Logo)
	assert.Equal(t, "image/png", e.LogoHeader.Get("Content-Type"))
	assert.Equal(t, "<logo@bank.test>", e.LogoHeader.Get("Content-Id"))
	assert.Contains(t, e.Related, `type="text/html"`)
}

// Verifies: MAIL-0006, MAIL-0007
func TestNoLineOfTheMessageIsLongerThan998Characters(t *testing.T) {
	long := message
	long.Text = strings.Repeat("long ", 400)
	long.HTML = []byte("<p>" + strings.Repeat("long ", 400) + "</p>")

	e := send(t, "Coastal Bank", long)

	for line := range strings.SplitSeq(e.Raw, "\r\n") {
		assert.LessOrEqual(t, len(line), 998, line)
	}

	assert.Equal(t, strings.Repeat("long ", 400), e.Text, "the long line is a soft line break only")
	assert.Equal(t, 2, strings.Count(e.Raw, "Content-Transfer-Encoding: quoted-printable\r\n"), "the text and the HTML")
}

func TestALineBreakInTheSubjectDoesNotAddAHeader(t *testing.T) {
	m := message
	m.Subject = "Share data with Budget\r\nBcc: attacker@example.com"

	e := send(t, "Coastal Bank", m)

	headers, _, _ := strings.Cut(e.Raw, "\r\n\r\n")
	assert.NotContains(t, headers, "\r\nBcc:")
	assert.Equal(t, 6, strings.Count(headers, "\r\n")+1, "the message has only the headers of the sender")
}

func TestASubjectWithCharactersThatAreNotASCIIIsEncoded(t *testing.T) {
	m := message
	m.Subject = "Données de Café"

	assert.Contains(t, send(t, "Coastal Bank", m).Raw, "Subject: =?utf-8?q?Donn=C3=A9es_de_Caf=C3=A9?=\r\n")
}

func TestALogoThatIsNotAPNGIsAnError(t *testing.T) {
	_, err := email.NewSender(email.Settings{SMTPAddress: "127.0.0.1:25", From: "no-reply@bank.test"}, "Coastal Bank",
		[]byte("GIF89a"))

	require.ErrorContains(t, err, "the logo is not a PNG image")
}

func TestARecipientThatTheServerRefusesIsAnError(t *testing.T) {
	server := emailtest.NewServer(t)
	server.RefuseRecipients()

	err := newSender(t, server.Address, "Coastal Bank").Send(t.Context(), message)

	require.ErrorContains(t, err, "give the recipient to the SMTP server")
	assert.Empty(t, server.Messages)
}

func TestAServerThatDoesNotListenIsAnError(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	err = newSender(t, address, "Coastal Bank").Send(t.Context(), message)

	require.ErrorContains(t, err, "connect to the SMTP server")
}
