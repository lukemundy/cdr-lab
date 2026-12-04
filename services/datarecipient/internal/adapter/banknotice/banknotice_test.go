package banknotice_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/authserver/jtistore"
	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banknotice"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

const (
	wattle   = "d7385786-d8b1-4d4b-bb80-b21616df1a4d"
	redgum   = "a3c1f7e2-9b4d-4e6a-8c2f-1d5e7b9a0c3e"
	endpoint = "https://sorrel:8581/arrangements/revoke"
)

// The JTI store deletes by the database time, thus a fixed date in the past makes each JTI expire immediately.
var requestTime = time.Now().UTC().Truncate(time.Second)

// bank is a data holder brand with a JWKS server. It signs as the data holder does: PS256, typ JWT, an aud string,
// iat and an exp after 5 minutes.
type bank struct {
	id      string
	key     crypto.Signer
	alg     jose.SignatureAlgorithm
	server  *httptest.Server
	fetches atomic.Int32
	mu      sync.Mutex
	kid     string
}

func newBank(t *testing.T, id string, alg jose.SignatureAlgorithm) *bank {
	t.Helper()

	var (
		key crypto.Signer
		err error
	)

	if alg == jose.ES256 {
		key, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	} else {
		key, err = rsa.GenerateKey(rand.Reader, 2048)
	}

	require.NoError(t, err)

	b := &bank{id: id, key: key, alg: alg, kid: "key-1"}
	b.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		b.fetches.Add(1)
		b.mu.Lock()
		defer b.mu.Unlock()

		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
			Key: key.Public(), KeyID: b.kid, Algorithm: string(alg), Use: "sig",
		}}})
	}))
	t.Cleanup(b.server.Close)

	return b
}

func (b *bank) claims(id string) map[string]any {
	return map[string]any{
		"iss": b.id, "sub": b.id, "aud": endpoint, "jti": id,
		"iat": requestTime.Unix(), "exp": requestTime.Add(5 * time.Minute).Unix(),
	}
}

func (b *bank) sign(t *testing.T, claims map[string]any) string {
	t.Helper()

	return signWith(t, b.alg, b.key, b.kid, claims)
}

func signWith(t *testing.T, alg jose.SignatureAlgorithm, key any, kid string, claims map[string]any) string {
	t.Helper()

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: alg, Key: jose.JSONWebKey{Key: key, KeyID: kid}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	require.NoError(t, err)

	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(t, err)

	return token
}

type brands map[string]domain.Bank

func (b brands) Brand(id string) (domain.Bank, bool) {
	brand, ok := b[id]

	return brand, ok
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) time() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.now = c.now.Add(d)
}

type harness struct {
	pool   *pgxpool.Pool
	banks  map[string]*bank
	brands brands
	clock  *clock
}

func newHarness(t *testing.T, banks ...*bank) *harness {
	t.Helper()

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	h := &harness{pool: pool, banks: map[string]*bank{}, brands: brands{}, clock: &clock{now: requestTime}}
	for _, b := range banks {
		h.banks[b.id] = b
		h.brands[b.id] = domain.Bank{BrandID: b.id, Status: "INACTIVE", JWKSEndpoint: b.server.URL + "/jwks"}
	}

	return h
}

// verifier uses the store of the database, as the service does, so that a new verifier is a restart.
func (h *harness) verifier(t *testing.T) *banknotice.Verifier {
	t.Helper()

	var tlsBank *bank
	for _, b := range h.banks {
		tlsBank = b
	}

	return banknotice.New(
		h.brands, jtistore.New(h.pool, "consumed_notice_jtis", 0), func() string { return endpoint },
		authserver.NewJWKSClient(tlsBank.server.Client().Transport), h.clock.time,
	)
}

func assertBearer(t *testing.T, v *banknotice.Verifier, token string, wantOK bool) {
	t.Helper()

	_, ok, err := v.VerifyBearer(t.Context(), token)
	require.NoError(t, err)
	assert.Equal(t, wantOK, ok)
}

// Verifies: DR-1220, DR-1221
func TestABearerJWTOfABrandInTheRegisterIsValidWithPS256OrES256(t *testing.T) {
	for _, alg := range []jose.SignatureAlgorithm{jose.PS256, jose.ES256} {
		t.Run(string(alg), func(t *testing.T) {
			b := newBank(t, wattle, alg)
			h := newHarness(t, b)

			brandID, ok, err := h.verifier(t).VerifyBearer(t.Context(), b.sign(t, b.claims("jti-1")))

			require.NoError(t, err)
			assert.True(t, ok, "also an inactive brand")
			assert.Equal(t, wattle, brandID)
		})
	}
}

// Verifies: DR-1219, DR-1220, DR-1221, DR-1222
func TestABearerJWTThatDoesNotObeyARuleIsNotValid(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	other := newBank(t, redgum, jose.PS256)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	for name, token := range map[string]func(map[string]any) string{
		"RS256": func(c map[string]any) string { return signWith(t, jose.RS256, b.key, b.kid, c) },
		"HS256": func(c map[string]any) string {
			return signWith(t, jose.HS256, []byte("0123456789abcdef0123456789abcdef"), b.kid, c)
		},
		"a key of a different bank": func(c map[string]any) string {
			return signWith(t, jose.PS256, other.key, b.kid, c)
		},
		"a key that is not in the JWKS": func(c map[string]any) string {
			return signWith(t, jose.PS256, rsaKey, "key-2", c)
		},
		"iss and sub are different": func(c map[string]any) string { c["sub"] = redgum; return b.sign(t, c) },
		"a brand that is not in the Register": func(c map[string]any) string {
			c["iss"], c["sub"] = "unknown", "unknown"
			return b.sign(t, c)
		},
		"a different aud": func(c map[string]any) string { c["aud"] = "https://sorrel:8581/jwks"; return b.sign(t, c) },
		"no jti":          func(c map[string]any) string { delete(c, "jti"); return b.sign(t, c) },
		"no exp":          func(c map[string]any) string { delete(c, "exp"); return b.sign(t, c) },
		"not a JWT":       func(map[string]any) string { return "not.a.jwt" },
		"an unsigned JWT": func(map[string]any) string { return "eyJhbGciOiJub25lIn0.eyJpc3MiOiJ4In0." },
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, b)

			assertBearer(t, h.verifier(t), token(b.claims("jti-1")), false)
		})
	}
}

// Verifies: DR-1222
func TestABearerJWTWithTheEndpointInAListOfAudiencesIsValid(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	claims := b.claims("jti-1")
	claims["aud"] = []string{"https://other.example", endpoint}

	assertBearer(t, newHarness(t, b).verifier(t), b.sign(t, claims), true)
}

// Verifies: DR-1223
func TestTheTimesOfABearerJWTHaveALeewayOf30Seconds(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)

	for name, tc := range map[string]struct {
		claim  string
		offset time.Duration
		ok     bool
	}{
		"exp 29 seconds before": {"exp", -29 * time.Second, true},
		"exp 31 seconds before": {"exp", -31 * time.Second, false},
		"iat 29 seconds after":  {"iat", 29 * time.Second, true},
		"iat 31 seconds after":  {"iat", 31 * time.Second, false},
		"nbf 29 seconds after":  {"nbf", 29 * time.Second, true},
		"nbf 31 seconds after":  {"nbf", 31 * time.Second, false},
	} {
		t.Run(name, func(t *testing.T) {
			claims := b.claims("jti-1")
			claims[tc.claim] = requestTime.Add(tc.offset).Unix()

			assertBearer(t, newHarness(t, b).verifier(t), b.sign(t, claims), tc.ok)
		})
	}
}

// Verifies: DR-1224
func TestAJTIIsAcceptedOneTimeFromEachBrandAlsoAfterARestart(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	other := newBank(t, redgum, jose.PS256)
	h := newHarness(t, b, other)
	v := h.verifier(t)

	assertBearer(t, v, b.sign(t, b.claims("jti-1")), true)
	assertBearer(t, v, b.sign(t, b.claims("jti-1")), false)
	assertBearer(t, h.verifier(t), b.sign(t, b.claims("jti-1")), false)

	otherV := banknotice.New(h.brands, jtistore.New(h.pool, "consumed_notice_jtis", 0),
		func() string { return endpoint }, authserver.NewJWKSClient(other.server.Client().Transport), h.clock.time)
	assertBearer(t, otherV, other.sign(t, other.claims("jti-1")), true)

	var keepUntil time.Time
	require.NoError(t, h.pool.QueryRow(t.Context(),
		"SELECT keep_until FROM consumed_notice_jtis WHERE jti = $1", wattle+" jti-1").Scan(&keepUntil))
	assert.True(t, requestTime.Add(5*time.Minute+30*time.Second).Equal(keepUntil), "30 seconds after the exp")
}

// Verifies: DR-1228
func TestAnArrangementJWTGivesItsArrangementIDAndObeysTheRulesOfTheBearer(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	other := newBank(t, redgum, jose.PS256)
	h := newHarness(t, b, other)
	v := h.verifier(t)

	claims := b.claims("jti-2")
	claims["cdr_arrangement_id"] = "arrangement-1"
	arrangementID, ok, err := v.VerifyArrangement(t.Context(), wattle, b.sign(t, claims))
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, "arrangement-1", arrangementID)

	for name, token := range map[string]func(map[string]any) string{
		"no cdr_arrangement_id": func(c map[string]any) string { delete(c, "cdr_arrangement_id"); return b.sign(t, c) },
		"an empty cdr_arrangement_id": func(c map[string]any) string {
			c["cdr_arrangement_id"] = ""
			return b.sign(t, c)
		},
		"a cdr_arrangement_id that is not a string": func(c map[string]any) string {
			c["cdr_arrangement_id"] = 42
			return b.sign(t, c)
		},
		"a different iss": func(c map[string]any) string {
			c["iss"], c["sub"] = redgum, redgum
			return other.sign(t, c)
		},
		"a different aud": func(c map[string]any) string { c["aud"] = "https://other.example"; return b.sign(t, c) },
	} {
		t.Run(name, func(t *testing.T) {
			c := b.claims("jti-" + name)
			c["cdr_arrangement_id"] = "arrangement-1"

			_, ok, err := v.VerifyArrangement(t.Context(), wattle, token(c))

			require.NoError(t, err)
			assert.False(t, ok)
		})
	}
}

// Verifies: DR-1228
func TestAnArrangementJWTWithTheJTIOfTheBearerJWTIsNotValid(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	v := newHarness(t, b).verifier(t)
	assertBearer(t, v, b.sign(t, b.claims("jti-1")), true)

	claims := b.claims("jti-1")
	claims["cdr_arrangement_id"] = "arrangement-1"
	_, ok, err := v.VerifyArrangement(t.Context(), wattle, b.sign(t, claims))

	require.NoError(t, err)
	assert.False(t, ok)
}

// Verifies: DR-1225
func TestTheJWKSOfABankIsKeptFor5MinutesAndGotAgainForANewKeyAtMostEach10Seconds(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	h := newHarness(t, b)
	v := h.verifier(t)

	assertBearer(t, v, b.sign(t, b.claims("jti-1")), true)
	assertBearer(t, v, b.sign(t, b.claims("jti-2")), true)
	assert.EqualValues(t, 1, b.fetches.Load(), "one copy for two notices")

	// The bank changes its key ID.
	b.mu.Lock()
	b.kid = "key-2"
	b.mu.Unlock()

	assertBearer(t, v, b.sign(t, b.claims("jti-3")), false)
	assert.EqualValues(t, 1, b.fetches.Load(), "no new copy within 10 seconds")

	h.clock.advance(11 * time.Second)

	claims := b.claims("jti-4")
	claims["iat"], claims["exp"] = h.clock.time().Unix(), h.clock.time().Add(5*time.Minute).Unix()
	assertBearer(t, v, b.sign(t, claims), true)
	assert.EqualValues(t, 2, b.fetches.Load(), "a new copy for a key ID that the copy does not have")

	h.clock.advance(5 * time.Minute)

	claims = b.claims("jti-5")
	claims["iat"], claims["exp"] = h.clock.time().Unix(), h.clock.time().Add(5*time.Minute).Unix()
	assertBearer(t, v, b.sign(t, claims), true)
	assert.EqualValues(t, 3, b.fetches.Load(), "a new copy after 5 minutes")
}

// Verifies: DR-1226
func TestTheRequestForTheJWKSOfABankFollowsNoRedirect(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	redirect := httptest.NewTLSServer(http.RedirectHandler(b.server.URL+"/jwks", http.StatusFound))
	t.Cleanup(redirect.Close)
	h := newHarness(t, b)
	h.brands[wattle] = domain.Bank{BrandID: wattle, JWKSEndpoint: redirect.URL + "/jwks"}

	v := banknotice.New(h.brands, jtistore.New(h.pool, "consumed_notice_jtis", 0), func() string { return endpoint },
		authserver.NewJWKSClient(redirect.Client().Transport), h.clock.time)

	assertBearer(t, v, b.sign(t, b.claims("jti-1")), false)
	assert.Zero(t, b.fetches.Load())
}

func TestABearerJWTBeforeTheFirstSSAIsNotValid(t *testing.T) {
	b := newBank(t, wattle, jose.PS256)
	h := newHarness(t, b)
	v := banknotice.New(h.brands, jtistore.New(h.pool, "consumed_notice_jtis", 0), func() string { return "" },
		authserver.NewJWKSClient(b.server.Client().Transport), h.clock.time)

	assertBearer(t, v, b.sign(t, b.claims("jti-1")), false)
}
