// Package banknotice verifies a bank's self-signed notice JWTs at the CDR Arrangement Revocation endpoint
// (services/datarecipient/design/arrangement-revocation.md, DR-1218 to DR-1228).
package banknotice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Leeway is the clock difference that the data recipient accepts in the time claims (DR-1223).
const Leeway = 30 * time.Second

var algorithms = []jose.SignatureAlgorithm{jose.PS256, jose.ES256}

type Brands interface {
	// Brand returns the data holder brand from the last copy of the Register, in any status.
	Brand(brandID string) (domain.Bank, bool)
}

type JTIs interface {
	// ConsumeUntil returns authserver.ErrJTIUsed for a JWT ID that the store keeps.
	ConsumeUntil(ctx context.Context, jti string, keepUntil time.Time) error
}

type Verifier struct {
	brands Brands
	jtis   JTIs
	// audience is the endpoint's URL, from the SSA. It is empty before the first SSA.
	audience func() string
	keys     *keyCache
	now      func() time.Time
}

// New fetches a bank's JWKS with client, which must trust only the deployment's public CAs (DR-1226).
func New(brands Brands, jtis JTIs, audience func() string, client *http.Client, now func() time.Time) *Verifier {
	return &Verifier{
		brands: brands, jtis: jtis, audience: audience, now: now,
		keys: &keyCache{client: client, now: now, entries: map[string]*keyEntry{}},
	}
}

type arrangementClaims struct {
	ArrangementID any `json:"cdr_arrangement_id"`
}

// errNotValid is a JWT that breaks a rule. It is not a data recipient failure.
var errNotValid = errors.New("the JWT is not valid")

func (v *Verifier) VerifyBearer(ctx context.Context, token string) (string, bool, error) {
	brandID, err := v.verify(ctx, "", token, nil)

	return outcome(brandID, err)
}

// VerifyArrangement refuses the bearer JWT's JWT ID, because the store keeps it (DR-1228).
func (v *Verifier) VerifyArrangement(ctx context.Context, bankBrandID, token string) (string, bool, error) {
	var claims arrangementClaims

	if _, err := v.verify(ctx, bankBrandID, token, &claims); err != nil {
		return outcome("", err)
	}

	arrangementID, isString := claims.ArrangementID.(string)
	if !isString || arrangementID == "" {
		return "", false, nil
	}

	return arrangementID, true, nil
}

func outcome(value string, err error) (string, bool, error) {
	switch {
	case errors.Is(err, errNotValid):
		return "", false, nil
	case err != nil:
		return "", false, err
	default:
		return value, true, nil
	}
}

// verify returns the iss's brand ID. A non-empty issuer must be the iss.
func (v *Verifier) verify(ctx context.Context, issuer, token string, into any) (string, error) {
	parsed, err := jwt.ParseSigned(token, algorithms)
	if err != nil {
		return "", errNotValid
	}

	var unverified jwt.Claims
	if err := parsed.UnsafeClaimsWithoutVerification(&unverified); err != nil {
		return "", errNotValid
	}

	brand, ok := v.brands.Brand(unverified.Issuer)
	if !ok || brand.JWKSEndpoint == "" || (issuer != "" && unverified.Issuer != issuer) {
		return "", errNotValid
	}

	key, err := v.keys.key(ctx, brand.JWKSEndpoint, parsed.Headers[0].KeyID)
	if err != nil {
		slog.WarnContext(ctx, "the data recipient has no key of the bank for the notice",
			"error.type", problem.ErrorTypes(err))

		return "", errNotValid
	}

	claims, ok := v.validClaims(parsed, key, into)
	if !ok {
		return "", errNotValid
	}

	err = v.jtis.ConsumeUntil(ctx, brand.BrandID+" "+claims.ID, claims.Expiry.Time().Add(Leeway))
	if errors.Is(err, authserver.ErrJTIUsed) {
		return "", errNotValid
	}

	if err != nil {
		return "", fmt.Errorf("use the JWT ID: %w", err)
	}

	return brand.BrandID, nil
}

// validClaims checks the signature, iss and sub, aud, the time claims and the presence of jti (DR-1220 to DR-1224).
func (v *Verifier) validClaims(parsed *jwt.JSONWebToken, key *jose.JSONWebKey, into any) (jwt.Claims, bool) {
	var claims jwt.Claims

	dest := []any{&claims}
	if into != nil {
		dest = append(dest, into)
	}

	if err := parsed.Claims(key.Key, dest...); err != nil {
		return jwt.Claims{}, false
	}

	audience := v.audience()
	if audience == "" || claims.Expiry == nil || claims.ID == "" || claims.Subject != claims.Issuer {
		return jwt.Claims{}, false
	}

	err := claims.ValidateWithLeeway(jwt.Expected{
		Issuer: claims.Issuer, AnyAudience: jwt.Audience{audience}, Time: v.now(),
	}, Leeway)

	return claims, err == nil
}
