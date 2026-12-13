// Package emailtest provides tests with a minimal SMTP server and a parser for the emails of the email library.
package emailtest

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Received is one message that the server received.
type Received struct {
	From, To string
	Data     string
}

// Server accepts one message per connection.
type Server struct {
	Address  string
	Messages chan Received
	refuse   atomic.Bool
}

// NewServer starts a server that stops at the end of the test.
func NewServer(t *testing.T) *Server {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	server := &Server{Address: listener.Addr().String(), Messages: make(chan Received, 8)}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go server.serve(conn)
		}
	}()

	return server
}

// RefuseRecipients makes the server answer RCPT with a permanent error.
func (s *Server) RefuseRecipients() { s.refuse.Store(true) }

func (s *Server) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()

	reader := bufio.NewReader(conn)
	reply := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }

	var message Received

	reply("220 test ESMTP")

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		command := strings.TrimRight(line, "\r\n")

		switch {
		case strings.HasPrefix(command, "EHLO"), strings.HasPrefix(command, "HELO"):
			reply("250 test")
		case strings.HasPrefix(command, "MAIL FROM:"):
			message.From = strings.Trim(strings.TrimPrefix(command, "MAIL FROM:"), "<>")

			reply("250 ok")
		case strings.HasPrefix(command, "RCPT TO:") && s.refuse.Load():
			reply("550 no such mailbox")
		case strings.HasPrefix(command, "RCPT TO:"):
			message.To = strings.Trim(strings.TrimPrefix(command, "RCPT TO:"), "<>")

			reply("250 ok")
		case command == "DATA":
			reply("354 send the message")

			message.Data = readData(reader)
			s.Messages <- message

			reply("250 accepted")
		case command == "QUIT":
			reply("221 bye")
			return
		default:
			reply("502 not implemented")
		}
	}
}

func readData(reader *bufio.Reader) string {
	var data strings.Builder

	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == ".\r\n" {
			return data.String()
		}

		// The client adds a dot before each line that starts with a dot (RFC 5321, section 4.5.2).
		data.WriteString(strings.TrimPrefix(line, "."))
	}
}

// Email is a message that the server received, with its parts decoded.
type Email struct {
	Received

	Header mail.Header
	// Raw is the data of the message as the server received it.
	Raw        string
	Text       string
	HTML       string
	Logo       []byte
	LogoHeader mail.Header
	// Related is the Content-Type of the HTML part and the logo.
	Related string
}

// Parse fails the test when the message does not have the structure that the email library produces.
func Parse(t *testing.T, r Received) Email {
	t.Helper()

	msg, err := mail.ReadMessage(strings.NewReader(r.Data))
	require.NoError(t, err, r.Data)

	e := Email{Received: r, Header: msg.Header, Raw: r.Data}

	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err)
	require.Equal(t, "multipart/alternative", mediaType)

	parts := multipart.NewReader(msg.Body, params["boundary"])

	text, err := parts.NextPart()
	require.NoError(t, err)
	assert.Equal(t, "text/plain; charset=utf-8", text.Header.Get("Content-Type"))
	e.Text = readAll(t, text)

	related, err := parts.NextPart()
	require.NoError(t, err)

	e.Related = related.Header.Get("Content-Type")
	mediaType, params, err = mime.ParseMediaType(e.Related)
	require.NoError(t, err)
	require.Equal(t, "multipart/related", mediaType)

	relatedParts := multipart.NewReader(related, params["boundary"])

	html, err := relatedParts.NextPart()
	require.NoError(t, err)
	assert.Equal(t, "text/html; charset=utf-8", html.Header.Get("Content-Type"))
	e.HTML = readAll(t, html)

	logo, err := relatedParts.NextPart()
	require.NoError(t, err)

	e.LogoHeader = mail.Header(logo.Header)
	e.Logo = []byte(readAll(t, logo))

	_, err = relatedParts.NextPart()
	require.ErrorIs(t, err, io.EOF, "the logo is the only image")

	_, err = parts.NextPart()
	require.ErrorIs(t, err, io.EOF, "the email has only the text part and the HTML part")

	return e
}

// readAll decodes the part: the multipart reader decodes quoted-printable, and this function decodes base64.
func readAll(t *testing.T, part *multipart.Part) string {
	t.Helper()

	data, err := io.ReadAll(part)
	require.NoError(t, err)

	if part.Header.Get("Content-Transfer-Encoding") == "base64" {
		decoded, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(data)))
		require.NoError(t, err)

		return string(decoded)
	}

	return string(data)
}

// PNG returns an empty PNG image of the given size.
func PNG(width, height int) []byte {
	var logo bytes.Buffer
	if err := png.Encode(&logo, image.NewNRGBA(image.Rect(0, 0, width, height))); err != nil {
		panic(err)
	}

	return logo.Bytes()
}
