// Package email sends an email with a plain text part, an HTML part and the logo of a brand, through an SMTP server.
//
// The specification is pkg/platform/email/DESIGN.md. Each service gives the content and the HTML of its emails.
package email

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"os"
	"strings"
	"time"
)

const (
	sendTimeout = 10 * time.Second
	// LogoHeight is the height of the logo in the HTML part, in CSS pixels. The PNG has 2 times this height.
	LogoHeight = 48
	// base64LineLength is the line length of RFC 2045, section 6.8.
	base64LineLength = 76
)

type Settings struct {
	// SMTPAddress is the host and port of the SMTP server.
	SMTPAddress string
	// From is the sender address, with no display name.
	From string
}

// LoadSettings reads SMTP_ADDRESS and MAIL_FROM. The errors name the recipients, for example "customers", and give
// exampleFrom as an example sender address.
func LoadSettings(recipients, exampleFrom string) (Settings, error) {
	settings := Settings{SMTPAddress: os.Getenv("SMTP_ADDRESS"), From: os.Getenv("MAIL_FROM")}

	if settings.SMTPAddress == "" {
		return Settings{}, errors.New(
			"set SMTP_ADDRESS to the host and port of the SMTP server that takes the emails to " + recipients,
		)
	}

	if settings.From == "" {
		return Settings{}, errors.New("set MAIL_FROM to the sender address of the emails to " + recipients)
	}

	// The brand name is the display name of the sender, and the brand directory is its only source.
	if from, err := mail.ParseAddress(settings.From); err != nil || from.Name != "" || from.Address != settings.From {
		return Settings{}, errors.New(
			"MAIL_FROM: give only the sender address, with no display name, for example " + exampleFrom,
		)
	}

	return settings, nil
}

// Sender uses SMTP with no TLS and no authentication.
type Sender struct {
	address  string
	from     string
	envelope string
	logo     []byte
	logoRef  Logo
	now      func() time.Time
}

// Logo gives the values for the image of the logo in the HTML part:
// <img src="cid:{{.ID}}" width="{{.Width}}" height="48">.
type Logo struct {
	ID string
	// Width is the width in CSS pixels at the height LogoHeight.
	Width int
}

type Message struct {
	To      string
	Subject string
	// Text is the plain text part. The sender changes each line end to CRLF.
	Text string
	// HTML is the HTML part, which refers to the logo with the cid: URL of Logo.
	HTML []byte
}

// NewSender gives a Sender that sends each email from the address of settings, with brandName as the display name,
// and with logoPNG, which is 2 times the height of the logo in the HTML part.
func NewSender(settings Settings, brandName string, logoPNG []byte) (Sender, error) {
	logo, err := png.DecodeConfig(bytes.NewReader(logoPNG))
	if err != nil {
		return Sender{}, fmt.Errorf("the logo is not a PNG image: %w", err)
	}

	_, domainPart, _ := strings.Cut(settings.From, "@")

	return Sender{
		address:  settings.SMTPAddress,
		from:     (&mail.Address{Name: brandName, Address: settings.From}).String(),
		envelope: settings.From,
		logo:     logoPNG,
		logoRef:  Logo{ID: "logo@" + domainPart, Width: logo.Width * LogoHeight / logo.Height},
		now:      time.Now,
	}, nil
}

func (s Sender) Logo() Logo { return s.logoRef }

func (s Sender) Send(ctx context.Context, message Message) error {
	data, err := s.message(message)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", s.address)
	if err != nil {
		return fmt.Errorf("connect to the SMTP server: %w", err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	host, _, _ := net.SplitHostPort(s.address)

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()

		return fmt.Errorf("start the SMTP session: %w", err)
	}

	defer func() { _ = client.Close() }()

	if err := s.transfer(client, message.To, data); err != nil {
		return err
	}

	return client.Quit()
}

func (s Sender) transfer(client *smtp.Client, to string, data []byte) error {
	if err := client.Mail(s.envelope); err != nil {
		return fmt.Errorf("give the sender to the SMTP server: %w", err)
	}

	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("give the recipient to the SMTP server: %w", err)
	}

	body, err := client.Data()
	if err != nil {
		return fmt.Errorf("start the message: %w", err)
	}

	if _, err := body.Write(data); err != nil {
		return fmt.Errorf("write the message: %w", err)
	}

	if err := body.Close(); err != nil {
		return fmt.Errorf("end the message: %w", err)
	}

	return nil
}

// message encodes the From header and the subject, so that a line break in them cannot add a header, and each part,
// so that no line is longer than 998 characters (RFC 5322, section 2.1.1).
func (s Sender) message(message Message) ([]byte, error) {
	var body bytes.Buffer

	alternative := multipart.NewWriter(&body)

	headers := []string{
		"From: " + s.from,
		"To: " + message.To,
		"Subject: " + mime.QEncoding.Encode("utf-8", message.Subject),
		"Date: " + s.now().UTC().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: " + mime.FormatMediaType("multipart/alternative", map[string]string{
			"boundary": alternative.Boundary(),
		}),
	}

	text := strings.ReplaceAll(strings.ReplaceAll(message.Text, "\r\n", "\n"), "\n", "\r\n")
	if err := writeQuotedPrintable(alternative, "text/plain; charset=utf-8", []byte(text)); err != nil {
		return nil, fmt.Errorf("make the text part: %w", err)
	}

	if err := s.writeRelated(alternative, message.HTML); err != nil {
		return nil, fmt.Errorf("make the HTML part: %w", err)
	}

	if err := alternative.Close(); err != nil {
		return nil, fmt.Errorf("make the message: %w", err)
	}

	return append([]byte(strings.Join(headers, "\r\n")+"\r\n\r\n"), body.Bytes()...), nil
}

// writeRelated writes the HTML part and the logo, which the HTML part refers to with a cid: URL (RFC 2392).
func (s Sender) writeRelated(alternative *multipart.Writer, html []byte) error {
	boundary := multipart.NewWriter(nil).Boundary()

	part, err := alternative.CreatePart(textproto.MIMEHeader{"Content-Type": {mime.FormatMediaType(
		"multipart/related", map[string]string{"boundary": boundary, "type": "text/html"},
	)}})
	if err != nil {
		return err
	}

	related := multipart.NewWriter(part)
	if err := related.SetBoundary(boundary); err != nil {
		return err
	}

	if err := writeQuotedPrintable(related, "text/html; charset=utf-8", html); err != nil {
		return err
	}

	logo, err := related.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {"image/png"},
		"Content-Transfer-Encoding": {"base64"},
		"Content-Id":                {"<" + s.logoRef.ID + ">"},
		"Content-Disposition":       {`inline; filename="logo.png"`},
	})
	if err != nil {
		return err
	}

	if _, err := logo.Write(base64Lines(s.logo)); err != nil {
		return err
	}

	return related.Close()
}

func writeQuotedPrintable(w *multipart.Writer, contentType string, data []byte) error {
	part, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {contentType},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}

	encoder := quotedprintable.NewWriter(part)
	if _, err := encoder.Write(data); err != nil {
		return err
	}

	return encoder.Close()
}

func base64Lines(data []byte) []byte {
	encoded := base64.StdEncoding.EncodeToString(data)

	var lines bytes.Buffer

	for len(encoded) > base64LineLength {
		lines.WriteString(encoded[:base64LineLength] + "\r\n")
		encoded = encoded[base64LineLength:]
	}

	lines.WriteString(encoded + "\r\n")

	return lines.Bytes()
}
