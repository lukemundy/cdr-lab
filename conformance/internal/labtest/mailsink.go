package labtest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// SinkEmail is an email that the mail sink of the lab keeps.
type SinkEmail struct {
	Subject string `json:"Subject"`
	Text    string `json:"Text"`
}

func mailSink(t *testing.T, path string, into any) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, Env(t, "MAIL_SINK_URL")+path, nil)
	require.NoError(t, err)

	resp, err := Client(t).Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	require.NoError(t, json.Unmarshal(body, into), string(body))
}

// EmailsTo returns the emails to the address, oldest first.
func EmailsTo(t *testing.T, address string) []SinkEmail {
	t.Helper()

	var found struct {
		Messages []struct {
			ID string `json:"ID"`
		} `json:"messages"`
	}

	mailSink(t, "/api/v1/search?"+url.Values{"query": {`to:"` + address + `"`}}.Encode(), &found)

	emails := make([]SinkEmail, len(found.Messages))
	// The mail sink returns the newest message first.
	for i, message := range found.Messages {
		mailSink(t, "/api/v1/message/"+message.ID, &emails[len(emails)-1-i])
	}

	return emails
}

// WaitForEmails returns the emails to the address, oldest first, once the address has the expected number of emails.
func WaitForEmails(t *testing.T, address string, want int) []SinkEmail {
	t.Helper()

	var emails []SinkEmail

	require.Eventually(t, func() bool {
		emails = EmailsTo(t, address)
		return len(emails) >= want
	}, PollLimit, 100*time.Millisecond, "the mail sink has %d emails to the address", want)
	require.Len(t, emails, want)

	return emails
}

func EmailCount(t *testing.T) int {
	t.Helper()

	var all struct {
		Total int `json:"total"`
	}

	mailSink(t, "/api/v1/messages?limit=1", &all)

	return all.Total
}

var emailOTP = regexp.MustCompile(`one-time password is ([0-9]{6})\.`)

// OTP returns the one-time password in a data holder email.
func (e SinkEmail) OTP(t *testing.T) string {
	t.Helper()

	match := emailOTP.FindStringSubmatch(e.Text)
	require.Len(t, match, 2, "the email has an OTP of 6 digits: %s", e.Text)

	return match[1]
}
