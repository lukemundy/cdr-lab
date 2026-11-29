package labtest

import (
	"crypto/tls"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Browser is the browser of one consumer or member. It keeps cookies, and it does not follow a redirect, so that a
// test can read each redirect.
type Browser struct {
	t      *testing.T
	client *http.Client
}

func NewBrowser(t *testing.T) *Browser {
	t.Helper()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)

	return &Browser{t: t, client: &http.Client{
		Timeout: RequestTimeout,
		Jar:     jar,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: PublicRoot(t), MinVersion: tls.VersionTLS12},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// WebPage is a response to a browser.
type WebPage struct {
	Status int
	Header http.Header
	Body   string
	// URL is the URL of the request.
	URL *url.URL
}

func (b *Browser) Do(req *http.Request) WebPage {
	b.t.Helper()

	resp, err := b.client.Do(req)
	require.NoError(b.t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(b.t, err)

	return WebPage{Status: resp.StatusCode, Header: resp.Header, Body: string(body), URL: req.URL}
}

func (b *Browser) Open(target string) WebPage {
	b.t.Helper()

	req, err := http.NewRequestWithContext(b.t.Context(), http.MethodGet, target, nil)
	require.NoError(b.t, err)

	return b.Do(req)
}

var (
	formAction = regexp.MustCompile(`<form method="post" action="([^"]+)">`)
	formToken  = regexp.MustCompile(`<input type="hidden" name="csrf_token" value="([^"]+)">`)
)

// Form gives the URL and the token of the forms of a page of the data holder, which all have the same two values.
func (p WebPage) Form(t *testing.T) (action *url.URL, token string) {
	t.Helper()

	actionMatch := formAction.FindStringSubmatch(p.Body)
	require.Len(t, actionMatch, 2, "the page has a form: %s", p.Body)
	tokenMatch := formToken.FindStringSubmatch(p.Body)
	require.Len(t, tokenMatch, 2, "the form has a token: %s", p.Body)

	action, err := p.URL.Parse(actionMatch[1])
	require.NoError(t, err)

	return action, tokenMatch[1]
}

// WithoutFormValues removes the two values of a page of the data holder that are different for each flow.
func WithoutFormValues(body string) string {
	return formToken.ReplaceAllString(formAction.ReplaceAllString(body, ""), "")
}

// Submit sends a form of the page with the fields, as the button with the action does.
func (b *Browser) Submit(from WebPage, action string, fields url.Values) WebPage {
	b.t.Helper()

	target, token := from.Form(b.t)

	form := url.Values{"csrf_token": {token}, "action": {action}}
	maps.Copy(form, fields)

	return b.Post(target, form)
}

func (b *Browser) Post(target *url.URL, form url.Values) WebPage {
	b.t.Helper()

	req, err := http.NewRequestWithContext(
		b.t.Context(), http.MethodPost, target.String(), strings.NewReader(form.Encode()),
	)
	require.NoError(b.t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return b.Do(req)
}
