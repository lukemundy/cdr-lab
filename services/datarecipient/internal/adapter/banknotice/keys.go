package banknotice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
)

const (
	// keysMaxAge and keysMinRetry are the copy rules of the JWKS of a bank (DR-1225).
	keysMaxAge   = 5 * time.Minute
	keysMinRetry = 10 * time.Second
	maxJWKSBytes = 1 << 20
)

var errUnknownKey = errors.New("the JWKS of the bank has no key with the key ID of the signature")

// keyCache keeps a copy of the JWKS of each bank, by the URL of its jwksEndpoint.
type keyCache struct {
	client *http.Client
	now    func() time.Time

	mu      sync.Mutex
	entries map[string]*keyEntry
}

type keyEntry struct {
	mu                 sync.Mutex
	keys               *jose.JSONWebKeySet
	fetched, attempted time.Time
}

func (c *keyCache) entry(url string) *keyEntry {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.entries[url]
	if !ok {
		e = &keyEntry{}
		c.entries[url] = e
	}

	return e
}

// key gets the JWKS again when the copy is older than keysMaxAge or has no key with the key ID, but not within
// keysMinRetry of the last attempt. It holds the lock of the bank during the request, so that notices at the same
// time get the JWKS one time.
func (c *keyCache) key(ctx context.Context, url, keyID string) (*jose.JSONWebKey, error) {
	e := c.entry(url)

	e.mu.Lock()
	defer e.mu.Unlock()

	now := c.now()
	key := findKey(e.keys, keyID)

	switch {
	case key != nil && now.Sub(e.fetched) < keysMaxAge:
		return key, nil
	case !e.attempted.IsZero() && now.Sub(e.attempted) < keysMinRetry:
		if key != nil {
			return key, nil
		}

		return nil, errUnknownKey
	}

	e.attempted = now

	keys, err := c.fetch(ctx, url)
	if err != nil {
		return nil, err
	}

	e.keys, e.fetched = keys, now

	if key = findKey(keys, keyID); key == nil {
		return nil, errUnknownKey
	}

	return key, nil
}

func findKey(keys *jose.JSONWebKeySet, keyID string) *jose.JSONWebKey {
	if keys == nil || keyID == "" {
		return nil
	}

	if found := keys.Key(keyID); len(found) == 1 {
		return &found[0]
	}

	return nil
}

func (c *keyCache) fetch(ctx context.Context, url string) (*jose.JSONWebKeySet, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the JWKS of the bank gave status %d", resp.StatusCode)
	}

	var keys jose.JSONWebKeySet
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSBytes)).Decode(&keys); err != nil {
		return nil, fmt.Errorf("read the JWKS of the bank: %w", err)
	}

	return &keys, nil
}
