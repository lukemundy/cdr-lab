// Package banklogo fetches a bank's logo from the logoUri of its brand on the Register.
package banklogo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const responseTimeout = 10 * time.Second

var _ app.LogoSource = Source{}

// NewClient returns a client that does not follow redirects, because a redirect could send the request to a host that
// the Register does not name. A nil transport means http.DefaultTransport.
func NewClient(transport http.RoundTripper) *http.Client {
	if transport == nil {
		transport = http.DefaultTransport
	}

	return &http.Client{
		Transport:     otelhttp.NewTransport(transport),
		Timeout:       responseTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

type Source struct {
	Client *http.Client
}

func (s Source) Logo(ctx context.Context, uri string) (string, []byte, error) {
	if u, err := url.Parse(uri); err != nil || u.Scheme != "https" || u.Host == "" {
		return "", nil, errors.New("the logoUri is not an https URL")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return "", nil, fmt.Errorf("create the request: %w", err)
	}

	resp, err := s.Client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", nil, fmt.Errorf("the bank gave the status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, app.MaxLogoBytes+1))
	if err != nil {
		return "", nil, fmt.Errorf("read the logo: %w", err)
	}

	return resp.Header.Get("Content-Type"), data, nil
}
