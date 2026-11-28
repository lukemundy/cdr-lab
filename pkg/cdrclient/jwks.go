package cdrclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

var errUnknownKey = errors.New("the JWKS of the data holder has no key with the key ID of the signature")

type jwksCache struct {
	mu      sync.Mutex
	entries map[string]*jwksEntry
}

type jwksEntry struct {
	mu                 sync.Mutex
	keys               *jose.JSONWebKeySet
	fetched, attempted time.Time
}

func (j *jwksCache) entry(issuer string) *jwksEntry {
	j.mu.Lock()
	defer j.mu.Unlock()

	e, ok := j.entries[issuer]
	if !ok {
		e = &jwksEntry{}
		j.entries[issuer] = e
	}

	return e
}

// verificationKey gets the JWKS again when the copy is older than providerMaxAge or has no key with the key ID, but
// not within providerMinRetry of the last fetch.
func (c *Client) verificationKey(ctx context.Context, issuer, keyID string) (*jose.JSONWebKey, error) {
	e := c.jwks.entry(issuer)

	e.mu.Lock()
	defer e.mu.Unlock()

	now := c.now()
	key := findKey(e.keys, keyID)

	switch {
	case key != nil && now.Sub(e.fetched) < providerMaxAge:
		return key, nil
	case !e.attempted.IsZero() && now.Sub(e.attempted) < providerMinRetry:
		if key != nil {
			return key, nil
		}

		return nil, errUnknownKey
	}

	e.attempted = now

	keys, err := c.fetchJWKS(ctx, issuer)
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

	if found := keys.Key(keyID); len(found) > 0 {
		return &found[0]
	}

	return nil
}

func (c *Client) fetchJWKS(ctx context.Context, issuer string) (*jose.JSONWebKeySet, error) {
	provider, err := c.provider(ctx, issuer)
	if err != nil {
		return nil, err
	}

	if provider.JWKSURI == "" {
		return nil, errors.New("cdrclient: the OpenID Provider configuration has no jwks_uri")
	}

	resp, err := c.do(ctx, call{
		method: http.MethodGet, target: provider.JWKSURI, route: endpointRoute(provider.JWKSURI), accept: http.StatusOK,
	})
	if err != nil {
		return nil, err
	}

	var keys jose.JSONWebKeySet
	if err := json.Unmarshal(resp.body, &keys); err != nil {
		return nil, fmt.Errorf("cdrclient: the JWKS of %s: %w", issuer, err)
	}

	return &keys, nil
}

// expectedJWT is the issuer of the data holder and the client ID of the registration.
type expectedJWT struct {
	issuer, clientID string
}

// verifyJWT wraps each fault of the JWT in invalid, so that a failure to get the JWKS is not a fault of the JWT.
func (c *Client) verifyJWT(ctx context.Context, token string, expected expectedJWT, invalid error, into ...any) error {
	if strings.Count(token, ".") == 4 {
		return fmt.Errorf("%w: it is encrypted", invalid)
	}

	parsed, err := jwt.ParseSigned(token, []jose.SignatureAlgorithm{jose.SignatureAlgorithm(signingAlg)})
	if err != nil {
		return fmt.Errorf("%w: %w", invalid, err)
	}

	key, err := c.verificationKey(ctx, expected.issuer, parsed.Headers[0].KeyID)
	if errors.Is(err, errUnknownKey) {
		return fmt.Errorf("%w: %w", invalid, err)
	}

	if err != nil {
		return err
	}

	var registered jwt.Claims
	if err := parsed.Claims(key.Key, append([]any{&registered}, into...)...); err != nil {
		return fmt.Errorf("%w: %w", invalid, err)
	}

	switch {
	case registered.Issuer != expected.issuer:
		return fmt.Errorf("%w: the iss is not the issuer of the data holder", invalid)
	case !slices.Contains(registered.Audience, expected.clientID):
		return fmt.Errorf("%w: the aud is not the client ID", invalid)
	case registered.Expiry == nil || !registered.Expiry.Time().After(c.now()):
		return fmt.Errorf("%w: it has expired", invalid)
	}

	return nil
}
