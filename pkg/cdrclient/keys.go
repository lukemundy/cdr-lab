package cdrclient

import (
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/uuid"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
)

const (
	minKeyBits    = 2048
	jwtLifetime   = 60 * time.Second
	assertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"

	formContentType = "application/x-www-form-urlencoded"
)

func checkSigningKeys(keys []authserver.SigningKey) error {
	if len(keys) == 0 {
		return errors.New("cdrclient: at least one signing key is required")
	}

	ids := map[string]bool{}

	for _, k := range keys {
		switch {
		case k.Key == nil || k.Key.N.BitLen() < minKeyBits:
			return fmt.Errorf("cdrclient: signing key %s is not an RSA key with at least %d bits", k.ID, minKeyBits)
		case k.ID == "":
			return errors.New("cdrclient: a signing key has no key ID")
		case ids[k.ID]:
			return fmt.Errorf("cdrclient: two signing keys have the key ID %s", k.ID)
		}

		ids[k.ID] = true
	}

	return nil
}

func (c *Client) JWKS() authserver.JWKS {
	return authserver.PublicJWKS(c.cfg.SigningKeys)
}

func (c *Client) sign(claims map[string]any) (string, error) {
	key := c.cfg.SigningKeys[0]

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.PS256, Key: jose.JSONWebKey{Key: key.Key, KeyID: key.ID}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	if err != nil {
		return "", err
	}

	return jwt.Signed(signer).Claims(claims).Serialize()
}

func (c *Client) jwtClaims(issuer, audience string) map[string]any {
	now := c.now()

	return map[string]any{
		"iss": issuer,
		"aud": audience,
		"jti": uuid.NewString(),
		"iat": now.Unix(),
		"exp": now.Add(jwtLifetime).Unix(),
	}
}

// Each call returns a new jti, so that the library uses each assertion once only.
func (c *Client) clientAssertion(clientID, issuer string) (string, error) {
	claims := c.jwtClaims(clientID, issuer)
	claims["sub"] = clientID

	return c.sign(claims)
}

// clientAuthentication returns the private_key_jwt form parameters for a token endpoint or a PAR endpoint.
func (c *Client) clientAuthentication(clientID, issuer string) (url.Values, error) {
	assertion, err := c.clientAssertion(clientID, issuer)
	if err != nil {
		return nil, err
	}

	return url.Values{
		"client_id":             {clientID},
		"client_assertion_type": {assertionType},
		"client_assertion":      {assertion},
	}, nil
}
