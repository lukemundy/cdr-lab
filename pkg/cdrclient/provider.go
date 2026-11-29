package cdrclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	providerMaxAge   = 5 * time.Minute
	providerMinRetry = 10 * time.Second
	discoveryPath    = "/.well-known/openid-configuration"
)

type providerConfiguration struct {
	Issuer                string `json:"issuer"`
	JWKSURI               string `json:"jwks_uri"`
	AuthorisationEndpoint string `json:"authorization_endpoint"`
	PAREndpoint           string `json:"pushed_authorization_request_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	RegistrationEndpoint  string `json:"registration_endpoint"`
	RevocationEndpoint    string `json:"cdr_arrangement_revocation_endpoint"`
}

type providerCache struct {
	mu      sync.Mutex
	entries map[string]*providerEntry
}

type providerEntry struct {
	mu        sync.Mutex
	cfg       *providerConfiguration
	fetched   time.Time
	attempted time.Time
	err       error
}

func (p *providerCache) entry(issuer string) *providerEntry {
	p.mu.Lock()
	defer p.mu.Unlock()

	e, ok := p.entries[issuer]
	if !ok {
		e = &providerEntry{}
		p.entries[issuer] = e
	}

	return e
}

// After a failed fetch, the next fetch is after providerMinRetry, also when the copy is older than providerMaxAge.
func (c *Client) provider(ctx context.Context, issuer string) (*providerConfiguration, error) {
	e := c.providers.entry(issuer)

	e.mu.Lock()
	defer e.mu.Unlock()

	now := c.now()

	switch {
	case e.cfg != nil && now.Sub(e.fetched) < providerMaxAge:
		return e.cfg, nil
	case !e.attempted.IsZero() && now.Sub(e.attempted) < providerMinRetry:
		if e.err != nil {
			return nil, e.err
		}

		return e.cfg, nil
	}

	e.attempted = now

	cfg, err := c.fetchProvider(ctx, issuer)
	if err != nil {
		e.err = err

		return nil, err
	}

	e.cfg, e.fetched, e.err = cfg, now, nil

	return cfg, nil
}

func (c *Client) fetchProvider(ctx context.Context, issuer string) (*providerConfiguration, error) {
	u, err := url.Parse(issuer)
	if err != nil {
		return nil, fmt.Errorf("cdrclient: the issuer is not a URL: %w", err)
	}

	resp, err := c.do(ctx, call{
		method: http.MethodGet, target: issuer + discoveryPath, route: u.Path + discoveryPath, accept: http.StatusOK,
	})
	if err != nil {
		return nil, err
	}

	var cfg providerConfiguration
	if err := json.Unmarshal(resp.body, &cfg); err != nil {
		return nil, fmt.Errorf("cdrclient: the OpenID Provider configuration of %s: %w", issuer, err)
	}

	if cfg.Issuer != issuer {
		return nil, fmt.Errorf("cdrclient: the OpenID Provider configuration of %s has a different issuer", issuer)
	}

	return &cfg, nil
}
