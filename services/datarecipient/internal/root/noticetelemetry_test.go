package root

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/authserver/jtistore"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/banknotice"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/publicapi"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const noticeBaseURI = "https://sorrel:8081"

// The values are invented, with values that a span has no other reason to contain.
//
//nolint:gosec // G101 reads the invented JWT IDs as credentials
const (
	noticeArrangementID = "arrangement-quokkaword"
	noticeBearerJTI     = "jti-numbatword"
	noticeArrangementJT = "jti-bilbyword"
)

type noticeBrands struct{ bank domain.Bank }

func (n noticeBrands) Brand(id string) (domain.Bank, bool) { return n.bank, id == n.bank.BrandID }

// fixedNotices gives err for each notice.
type fixedNotices struct{ err error }

func (f fixedNotices) ReceiveNotice(context.Context, string, string) error { return f.err }

func signNotice(t *testing.T, key *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()

	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.PS256, Key: jose.JSONWebKey{Key: key, KeyID: "key-1"}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	require.NoError(t, err)

	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(t, err)

	return token
}

// Verifies: DR-1235, DR-0018, DR-0001
func TestANoticePutsNoJWTJTIOrArrangementIDInTheSpansMetricsOrLogs(t *testing.T) {
	spans, metrics, logs := recordTelemetry(t)

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwks := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{
			Key: key.Public(), KeyID: "key-1", Algorithm: "PS256", Use: "sig",
		}}})
	}))
	t.Cleanup(jwks.Close)

	pool := databasetest.New(t)
	require.NoError(t, migrate(t.Context(), pool))

	verifier := banknotice.New(
		noticeBrands{domain.Bank{BrandID: flowBankBrandID, JWKSEndpoint: jwks.URL + "/jwks"}},
		jtistore.New(pool, noticeJTITable, 0), func() string { return noticeBaseURI + publicapi.RevocationPath },
		authserver.NewJWKSClient(jwks.Client().Transport), time.Now,
	)

	claims := func(jti, arrangementID string) map[string]any {
		c := map[string]any{
			"iss": flowBankBrandID, "sub": flowBankBrandID, "aud": noticeBaseURI + publicapi.RevocationPath,
			"jti": jti, "iat": time.Now().Unix(), "exp": time.Now().Add(5 * time.Minute).Unix(),
		}
		if arrangementID != "" {
			c["cdr_arrangement_id"] = arrangementID
		}

		return c
	}

	var tokens []string

	for i, notices := range []publicapi.Notices{
		fixedNotices{},
		fixedNotices{err: app.ErrInvalidArrangement},
		fixedNotices{err: errors.New(noticeArrangementID)},
	} {
		p := readyParticipant
		p.NoticeJWTs, p.Notices = verifier, notices
		public := buildListeners(t, p)[2]

		suffix := string(rune('a' + i))
		bearer := signNotice(t, key, claims(noticeBearerJTI+suffix, ""))
		arrangement := signNotice(t, key, claims(noticeArrangementJT+suffix, noticeArrangementID))
		tokens = append(tokens, bearer, arrangement)

		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, noticeBaseURI+publicapi.RevocationPath,
			strings.NewReader(url.Values{"cdr_arrangement_jwt": {arrangement}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Authorization", "Bearer "+bearer)

		rec := httptest.NewRecorder()
		public.Handler.ServeHTTP(rec, r)
		require.Contains(t, []int{http.StatusNoContent, http.StatusUnprocessableEntity, http.StatusInternalServerError},
			rec.Code)
	}

	assertNoSecretInTelemetry(t, spans, metrics, logs, append(tokens,
		noticeArrangementID, noticeBearerJTI, noticeArrangementJT))

	outcomes := map[string]int{}
	brands := 0

	for _, span := range spans.Ended() {
		for _, a := range span.Attributes() {
			switch a.Key {
			case "app.notice.outcome":
				outcomes[a.Value.AsString()]++
			case "app.data_holder_brand.id":
				assert.Equal(t, flowBankBrandID, a.Value.AsString())

				brands++
			}
		}
	}

	assert.Equal(t, map[string]int{"accepted": 1, "invalid_arrangement": 1}, outcomes)
	assert.Equal(t, 3, brands)
}
