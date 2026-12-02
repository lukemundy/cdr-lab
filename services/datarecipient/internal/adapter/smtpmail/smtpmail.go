// Package smtpmail sends the emails of the data recipient through an SMTP server, with the brand of the data
// recipient in the header and the colours of the lab brand in the body.
//
// The specification is services/datarecipient/design/email.md.
package smtpmail

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/lukemundy/cdr-lab/pkg/platform/email"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

//go:embed templates/email.html
var templateFiles embed.FS

var page = template.Must(template.ParseFS(templateFiles, "templates/email.html"))

type Brand struct {
	// Name is the brand name, which is also the display name of the sender.
	Name string
	// Logo is a PNG image, 2 times the height of the logo in the email.
	Logo []byte
	// Header and HeaderText are hex colours of the header: the brand colour and the text on it.
	Header, HeaderText string
}

// HeaderColours gives the colours of the header from the hex colours of the design system roles of the brand.
func HeaderColours(roles map[string]string) (header, text string) {
	return roles["brand"], roles["fg-on-brand"]
}

type Mailer struct {
	sender email.Sender
	brand  Brand
}

var _ app.Mailer = Mailer{}

func New(settings email.Settings, brand Brand) (Mailer, error) {
	sender, err := email.NewSender(settings, brand.Name, brand.Logo)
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
		To: to, Subject: message.Subject, Text: m.text(message), HTML: html.Bytes(),
	})
}

func (m Mailer) footer() []string {
	return []string{domain.PasswordStatement(m.brand.Name), domain.DemonstrationStatement(m.brand.Name)}
}

func (m Mailer) text(message domain.Email) string {
	paragraphs := []string{message.Heading}
	for i, paragraph := range message.Paragraphs {
		paragraphs = append(paragraphs, paragraph)
		for _, list := range listsAfter(message.Lists, i) {
			paragraphs = append(paragraphs, list.Title+":\n- "+strings.Join(list.Items, "\n- "))
		}
	}

	for _, link := range append([]domain.Link{message.Button}, message.Links...) {
		paragraphs = append(paragraphs, link.Text+": "+link.URL)
	}

	return strings.Join(append(paragraphs, m.footer()...), "\n\n") + "\n"
}

func listsAfter(lists []domain.List, paragraph int) []domain.List {
	var after []domain.List

	for _, list := range lists {
		if list.After == paragraph {
			after = append(after, list)
		}
	}

	return after
}

type view struct {
	domain.Email

	Brand              string
	Header, HeaderText string
	Lab                email.LabColours
	Footer             []string
	LogoID             string
	LogoWidth          int
}

func (m Mailer) view(message domain.Email) view {
	logo := m.sender.Logo()

	return view{
		Email:  message,
		Brand:  m.brand.Name,
		Header: m.brand.Header, HeaderText: m.brand.HeaderText,
		Lab:       email.Lab,
		Footer:    m.footer(),
		LogoID:    logo.ID,
		LogoWidth: logo.Width,
	}
}

func (v view) ListsAfter(paragraph int) []domain.List {
	return listsAfter(v.Lists, paragraph)
}
