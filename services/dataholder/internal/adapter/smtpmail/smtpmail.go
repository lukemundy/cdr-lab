// Package smtpmail sends the emails of the data holder through an SMTP server, with the brand of the data holder.
package smtpmail

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/app"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/domain"
)

//go:embed templates/otp.html
var templateFiles embed.FS

var page = template.Must(template.ParseFS(templateFiles, "templates/otp.html"))

type Brand struct {
	// Name is the brand name, which is also the display name of the sender.
	Name string
	// Logo is a PNG image, 2 times the height of the logo in the email.
	Logo    []byte
	Colours Colours
}

// Colours are the hex colours of the email. Each text colour is legible on its background: Text and Heading on Surface,
// and Muted on Page. The logo is legible on Brand.
type Colours struct {
	Brand, Page, Surface, Border, Text, Heading, Muted string
}

// RoleColours gives the colours from the hex colours of the design system roles, with the lab colours in the body of a
// dark brand. Each pair of the email is a pair that the contrast test of the design system checks.
func RoleColours(roles map[string]string, dark bool) Colours {
	if dark {
		return Colours{
			Brand: roles["brand"], Page: email.Lab.Page, Surface: email.Lab.Surface, Border: email.Lab.Border,
			Text: email.Lab.Text, Heading: email.Lab.Heading, Muted: email.Lab.Muted,
		}
	}

	return Colours{
		Brand: roles["brand"], Page: roles["page"], Surface: roles["surface"], Border: roles["border"],
		Text: roles["fg"], Heading: roles["heading"], Muted: roles["fg-muted"],
	}
}

type Mailer struct {
	sender email.Sender
	brand  Brand
}

var _ app.Mailer = Mailer{}

// New gives a Mailer for the SMTP server at address (host:port), which sends each email from the address from, with
// the brand name as the display name.
func New(address, from string, brand Brand) (Mailer, error) {
	sender, err := email.NewSender(email.Settings{SMTPAddress: address, From: from}, brand.Name, brand.Logo)
	if err != nil {
		return Mailer{}, err
	}

	return Mailer{sender: sender, brand: brand}, nil
}

func (m Mailer) Send(ctx context.Context, to string, message domain.Email) error {
	var html bytes.Buffer
	if err := page.Execute(&html, m.view(message)); err != nil {
		return fmt.Errorf("make the HTML part: %w", err)
	}

	return m.sender.Send(ctx, email.Message{
		To: to, Subject: message.Subject, Text: text(message, m.brand.Name), HTML: html.Bytes(),
	})
}

func text(message domain.Email, bank string) string {
	paragraphs := append(append([]string{message.Heading}, message.Paragraphs...), domain.DemonstrationNotice(bank))

	return strings.Join(paragraphs, "\n\n") + "\n"
}

type view struct {
	domain.Email

	Bank      string
	Footer    string
	Colours   Colours
	LogoID    string
	LogoWidth int
}

func (m Mailer) view(message domain.Email) view {
	logo := m.sender.Logo()

	return view{
		Email:     message,
		Bank:      m.brand.Name,
		Footer:    domain.DemonstrationNotice(m.brand.Name),
		Colours:   m.brand.Colours,
		LogoID:    logo.ID,
		LogoWidth: logo.Width,
	}
}
