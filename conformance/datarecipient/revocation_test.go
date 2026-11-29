//go:build conformance

package datarecipient

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/conformance/internal/labtest"
)

const (
	// testBrandID is the test data holder brand of services/register/seed/example.json (CONF-0072). No service runs
	// it: the JWKS server of this package serves its keys.
	testBrandID    = "190d9834-ca17-4118-bbc2-6c55053bccd4"
	revocationPath = "/arrangements/revoke"
	formType       = "application/x-www-form-urlencoded"
	pollInterval   = 500 * time.Millisecond

	invalidArrangement = "urn:au-cds:error:cds-all:Authorisation/InvalidArrangement"
	fieldMissing       = "urn:au-cds:error:cds-all:Field/Missing"
	fieldInvalid       = "urn:au-cds:error:cds-all:Field/Invalid"
	expectedError      = "urn:au-cds:error:cds-all:GeneralError/Expected"
	refusedJWT         = `Bearer error="invalid_token"`
)

type signer struct {
	alg jose.SignatureAlgorithm
	key crypto.Signer
	kid string
}

func (s signer) sign(t *testing.T, claims map[string]any) string {
	t.Helper()

	return labtest.SignJWT(t, s.alg, s.key, s.kid, claims)
}

// unsigned gives a JWT with the algorithm none.
func unsigned(t *testing.T, claims map[string]any) string {
	t.Helper()

	payload, err := json.Marshal(claims)
	require.NoError(t, err)

	encode := base64.RawURLEncoding.EncodeToString

	return encode([]byte(`{"alg":"none","typ":"JWT"}`)) + "." + encode(payload) + "."
}

// notice has the claims of the two JWTs of a notice, which a test can change before it sends the notice.
type notice struct {
	bearer      map[string]any
	arrangement map[string]any
	// form has the form fields other than cdr_arrangement_jwt.
	form url.Values
}

func claims(issuer, audience string) map[string]any {
	now := time.Now()

	return map[string]any{
		"iss": issuer, "sub": issuer, "aud": audience, "jti": rand.Text(),
		"iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	}
}

func newNotice(issuer, audience, arrangementID string) notice {
	arrangement := claims(issuer, audience)
	arrangement["cdr_arrangement_id"] = arrangementID

	return notice{bearer: claims(issuer, audience), arrangement: arrangement, form: url.Values{}}
}

type noticeReply struct {
	status int
	header http.Header
	body   []byte
}

// requireCDSError checks the CDS error format of the response (DR-1216). An empty detail is not checked.
func (r noticeReply) requireCDSError(t *testing.T, status int, code, detail string) {
	t.Helper()
	require.Equal(t, status, r.status, string(r.body))

	var body struct {
		Errors []struct {
			Code   string `json:"code"`
			Title  string `json:"title"`
			Detail string `json:"detail"`
		} `json:"errors"`
	}
	require.NoError(t, json.Unmarshal(r.body, &body), string(r.body))
	require.Len(t, body.Errors, 1)
	assert.Equal(t, code, body.Errors[0].Code)
	assert.NotEmpty(t, body.Errors[0].Title)

	if detail != "" {
		assert.Equal(t, detail, body.Errors[0].Detail)
	}
}

// requireUnauthorised checks a 401 with no body (DR-1216, DR-1218, DR-1219).
func (r noticeReply) requireUnauthorised(t *testing.T, challenge string) {
	t.Helper()
	require.Equal(t, http.StatusUnauthorized, r.status, string(r.body))
	assert.Equal(t, challenge, r.header.Get("WWW-Authenticate"))
	assert.Empty(t, r.body)
}

// send gives no x-v header, because the endpoint has no version (DR-1213).
func send(t *testing.T, method, endpoint, authorization, contentType, body string) noticeReply {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, endpoint, strings.NewReader(body))
	require.NoError(t, err)

	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := labtest.Client(t).Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Empty(t, resp.Header.Get("x-v"), "the response has no x-v")

	return noticeReply{status: resp.StatusCode, header: resp.Header, body: data}
}

// revocationEndpoint is the URL of the endpoint from the recipient base URI of the Register record (DR-1217). It is
// also the aud of a valid JWT (DR-1222).
func revocationEndpoint(t *testing.T) string {
	t.Helper()

	return registeredSoftwareProduct(t).RecipientBaseURI + revocationPath
}

type testBrand struct {
	endpoint string
	keys     *labtest.RecipientKeys
}

func (b testBrand) ps256() signer { return signer{alg: jose.PS256, key: b.keys.RSA, kid: "rsa"} }

func (b testBrand) notice(arrangementID string) notice {
	return newNotice(testBrandID, b.endpoint, arrangementID)
}

func (b testBrand) send(t *testing.T, n notice) noticeReply {
	t.Helper()

	return b.sendSigned(t, n, b.ps256(), b.ps256())
}

func (b testBrand) sendSigned(t *testing.T, n notice, bearer, arrangement signer) noticeReply {
	t.Helper()

	form := url.Values{}
	maps.Copy(form, n.form)

	if n.arrangement != nil {
		form.Set("cdr_arrangement_jwt", arrangement.sign(t, n.arrangement))
	}

	return send(t, http.MethodPost, b.endpoint, "Bearer "+bearer.sign(t, n.bearer), formType, form.Encode())
}

// newTestBrand serves the JWKS of the test data holder brand. Before the first check, it sends notices for an unknown
// arrangement until one gets 422, because the data recipient knows the brand only after its copy of the Register
// (CONF-0074).
func newTestBrand(t *testing.T) testBrand {
	t.Helper()

	interval, err := time.ParseDuration(labtest.Env(t, "DATARECIPIENT_REGISTER_CACHE_INTERVAL"))
	require.NoError(t, err)

	brand := testBrand{endpoint: revocationEndpoint(t), keys: labtest.ServeJWKS(t, "DATARECIPIENT_JWKS_LISTEN_ADDRESS")}

	require.Eventually(t, func() bool {
		return brand.send(t, brand.notice(rand.Text())).status == http.StatusUnprocessableEntity
	}, interval+2*time.Second, pollInterval, "the data recipient knows the test data holder brand")

	return brand
}

// Verifies: DR-1212, DR-1213, DR-1214, DR-1215, DR-1216
func TestTheRevocationEndpointRefusesADifferentMethodAndADifferentContentType(t *testing.T) {
	endpoint := revocationEndpoint(t)

	t.Run("a GET gets 405", func(t *testing.T) {
		reply := send(t, http.MethodGet, endpoint, "", "", "")

		reply.requireCDSError(t, http.StatusMethodNotAllowed, expectedError, "")
		assert.Equal(t, http.MethodPost, reply.header.Get("Allow"))
	})

	t.Run("a JSON body gets 415", func(t *testing.T) {
		reply := send(t, http.MethodPost, endpoint, "", "application/json", `{"cdr_arrangement_id":"x"}`)

		reply.requireCDSError(t, http.StatusUnsupportedMediaType, expectedError, "")
	})
}

// The bearer JWT has the issuer of the default preset brand, or of no brand, and no key of the brand signs it. The
// tests need no wait for the copy of the Register.
// Verifies: DR-1218, DR-1219, DR-1220, DR-1221
func TestTheRevocationEndpointRefusesANoticeWithNoValidSignatureOfTheBank(t *testing.T) {
	endpoint := revocationEndpoint(t)
	bank := labtest.Env(t, "DATAHOLDER_BRAND_ID")

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	notBankKey := signer{alg: jose.PS256, key: key, kid: "rsa"}

	form := func(t *testing.T, issuer string) string {
		t.Helper()

		n := newNotice(issuer, endpoint, rand.Text())

		return url.Values{"cdr_arrangement_jwt": {notBankKey.sign(t, n.arrangement)}}.Encode()
	}

	t.Run("no Authorization header", func(t *testing.T) {
		send(t, http.MethodPost, endpoint, "", formType, form(t, bank)).requireUnauthorised(t, "Bearer")
	})

	t.Run("a different scheme", func(t *testing.T) {
		send(t, http.MethodPost, endpoint, "Basic Y29uZm9ybWFuY2U6dGVzdA==", formType, form(t, bank)).
			requireUnauthorised(t, "Bearer")
	})

	t.Run("a key that is not of the bank", func(t *testing.T) {
		bearer := notBankKey.sign(t, claims(bank, endpoint))

		send(t, http.MethodPost, endpoint, "Bearer "+bearer, formType, form(t, bank)).
			requireUnauthorised(t, refusedJWT)
	})

	t.Run("the algorithm none", func(t *testing.T) {
		bearer := unsigned(t, claims(bank, endpoint))

		send(t, http.MethodPost, endpoint, "Bearer "+bearer, formType, form(t, bank)).
			requireUnauthorised(t, refusedJWT)
	})

	t.Run("an issuer that is not a brand on the Register", func(t *testing.T) {
		issuer := strings.ToLower(rand.Text())
		bearer := notBankKey.sign(t, claims(issuer, endpoint))

		send(t, http.MethodPost, endpoint, "Bearer "+bearer, formType, form(t, issuer)).
			requireUnauthorised(t, refusedJWT)
	})

	t.Run("an iss that is not the sub", func(t *testing.T) {
		c := claims(bank, endpoint)
		c["sub"] = testBrandID
		bearer := notBankKey.sign(t, c)

		send(t, http.MethodPost, endpoint, "Bearer "+bearer, formType, form(t, bank)).
			requireUnauthorised(t, refusedJWT)
	})
}

// The test data holder brand signs each notice with a key of its JWKS, so each check after the signature has a test.
// Verifies: CONF-0072, CONF-0074, DR-1221, DR-1222, DR-1223, DR-1227, DR-1228, DR-1229, DR-1231
func TestTheRevocationEndpointChecksEachNoticeOfTheBankAfterTheSignature(t *testing.T) {
	brand := newTestBrand(t)
	ec := signer{alg: jose.ES256, key: brand.keys.EC, kid: "ec"}
	rs256 := signer{alg: jose.RS256, key: brand.keys.RSA, kid: "rsa"}

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	notBrandKey := signer{alg: jose.PS256, key: key, kid: "rsa"}

	t.Run("an unknown arrangement gets 422 with PS256 and ES256", func(t *testing.T) {
		for _, s := range []signer{brand.ps256(), ec} {
			id := rand.Text()

			brand.sendSigned(t, brand.notice(id), s, s).
				requireCDSError(t, http.StatusUnprocessableEntity, invalidArrangement, id)
		}
	})

	t.Run("a form with the same cdr_arrangement_id gets 422", func(t *testing.T) {
		id := rand.Text()
		n := brand.notice(id)
		n.form.Set("cdr_arrangement_id", id)

		brand.send(t, n).requireCDSError(t, http.StatusUnprocessableEntity, invalidArrangement, id)
	})

	unauthorised := map[string]func(n *notice){
		"an aud of a different endpoint": func(n *notice) {
			n.bearer["aud"] = "https://recipient.example" + revocationPath
		},
		"an exp more than 30 seconds ago": func(n *notice) {
			n.bearer["iat"] = time.Now().Add(-3 * time.Minute).Unix()
			n.bearer["exp"] = time.Now().Add(-time.Minute).Unix()
		},
		"an iat more than 30 seconds after the request": func(n *notice) {
			n.bearer["iat"] = time.Now().Add(time.Minute).Unix()
			n.bearer["exp"] = time.Now().Add(2 * time.Minute).Unix()
		},
		"no exp": func(n *notice) { delete(n.bearer, "exp") },
	}
	for name, change := range unauthorised {
		t.Run(name+" gets 401", func(t *testing.T) {
			n := brand.notice(rand.Text())
			change(&n)

			brand.send(t, n).requireUnauthorised(t, refusedJWT)
		})
	}

	t.Run("RS256 gets 401", func(t *testing.T) {
		brand.sendSigned(t, brand.notice(rand.Text()), rs256, rs256).requireUnauthorised(t, refusedJWT)
	})

	t.Run("a bearer JWT that the data recipient accepted before gets 401", func(t *testing.T) {
		first := brand.notice(rand.Text())
		brand.send(t, first).requireCDSError(t, http.StatusUnprocessableEntity, invalidArrangement,
			first.arrangement["cdr_arrangement_id"].(string))

		again := brand.notice(rand.Text())
		again.bearer = first.bearer

		brand.send(t, again).requireUnauthorised(t, refusedJWT)
	})

	t.Run("no cdr_arrangement_jwt gets 400", func(t *testing.T) {
		n := brand.notice(rand.Text())
		n.form.Set("cdr_arrangement_id", n.arrangement["cdr_arrangement_id"].(string))
		n.arrangement = nil

		brand.send(t, n).requireCDSError(t, http.StatusBadRequest, fieldMissing, "cdr_arrangement_jwt")
	})

	invalidJWT := map[string]func(n *notice){
		"the jti of the bearer JWT":   func(n *notice) { n.arrangement["jti"] = n.bearer["jti"] },
		"no cdr_arrangement_id":       func(n *notice) { delete(n.arrangement, "cdr_arrangement_id") },
		"an empty cdr_arrangement_id": func(n *notice) { n.arrangement["cdr_arrangement_id"] = "" },
		"a different iss":             func(n *notice) { n.arrangement["iss"], n.arrangement["sub"] = "x", "x" },
		"an aud of a different endpoint": func(n *notice) {
			n.arrangement["aud"] = "https://recipient.example" + revocationPath
		},
		"an exp more than 30 seconds ago": func(n *notice) {
			n.arrangement["iat"] = time.Now().Add(-3 * time.Minute).Unix()
			n.arrangement["exp"] = time.Now().Add(-time.Minute).Unix()
		},
	}
	for name, change := range invalidJWT {
		t.Run("a cdr_arrangement_jwt with "+name+" gets 400", func(t *testing.T) {
			n := brand.notice(rand.Text())
			change(&n)

			brand.send(t, n).requireCDSError(t, http.StatusBadRequest, fieldInvalid, "cdr_arrangement_jwt")
		})
	}

	t.Run("a cdr_arrangement_jwt with a key that is not of the brand gets 400", func(t *testing.T) {
		brand.sendSigned(t, brand.notice(rand.Text()), brand.ps256(), notBrandKey).
			requireCDSError(t, http.StatusBadRequest, fieldInvalid, "cdr_arrangement_jwt")
	})

	t.Run("a different cdr_arrangement_id in the form gets 400", func(t *testing.T) {
		n := brand.notice(rand.Text())
		n.form.Set("cdr_arrangement_id", rand.Text())

		brand.send(t, n).requireCDSError(t, http.StatusBadRequest, fieldInvalid, "cdr_arrangement_id")
	})
}

type dashboardConsent struct {
	ConsentID         string     `json:"consentId"`
	Status            string     `json:"status"`
	CollectionEndedAt *time.Time `json:"collectionEndedAt"`
}

func consentOnTheDashboard(t *testing.T, app webApp, consentID string) dashboardConsent {
	t.Helper()

	var dashboard struct {
		Consents []dashboardConsent `json:"consents"`
	}
	app.callFor(http.MethodGet, "/api/consents", nil, http.StatusOK, &dashboard)

	for _, c := range dashboard.Consents {
		if c.ConsentID == consentID {
			return c
		}
	}

	t.Fatalf("the dashboard has no consent %s", consentID)

	return dashboardConsent{}
}

func arrangementOf(t *testing.T, customer bankCustomer) labtest.BankArrangement {
	t.Helper()

	arrangements := labtest.BankArrangements(t, customer.customer.CustomerNumber)
	require.Len(t, arrangements, 1, "the bank has the arrangement of the connection")

	return arrangements[0]
}

// The customer withdraws the authorisation at the bank, and the bank sends the notice.
// Verifies: CONF-0075, DR-1230, DR-1232, DR-1243, DR-1254
func TestABankEndsAnArrangementAndTheDataRecipientEndsTheCollection(t *testing.T) {
	product := registeredSoftwareProduct(t)
	browser := labtest.NewBrowser(t)
	app := newWebApp(t, browser, product)
	customer := newBankCustomer(t)

	consentID := connectTheDefaultBank(t, browser, app, product, customer)
	arrangement := arrangementOf(t, customer)

	reply := labtest.WithdrawBankArrangement(t, customer.customer.CustomerNumber, arrangement.ArrangementID)
	require.Equal(t, http.StatusOK, reply.Status, string(reply.Body))

	require.Eventually(t, func() bool { return arrangementOf(t, customer).NoticeStatus == "COMPLETE" },
		labtest.PollLimit, pollInterval, "the data recipient responds to the notice")

	consent := consentOnTheDashboard(t, app, consentID)
	assert.Equal(t, "ended_by_bank", consent.Status)
	assert.NotNil(t, consent.CollectionEndedAt, "the dashboard has the time of the notice")

	page := app.call(http.MethodPost, "/api/connections/"+consentID+"/collection-runs", nil)
	assert.Equal(t, http.StatusConflict, page.Status, "the connection has no collection after the notice: %s",
		page.Body)
}

// A bank cannot end the arrangement of a different bank: the test data holder brand sends a valid notice for the
// arrangement of the default preset brand.
// Verifies: CONF-0076, DR-1220, DR-1231
func TestTheRevocationEndpointRefusesANoticeForTheArrangementOfADifferentBank(t *testing.T) {
	brand := newTestBrand(t)
	product := registeredSoftwareProduct(t)
	browser := labtest.NewBrowser(t)
	app := newWebApp(t, browser, product)
	customer := newBankCustomer(t)

	consentID := connectTheDefaultBank(t, browser, app, product, customer)
	arrangementID := arrangementOf(t, customer).ArrangementID

	brand.send(t, brand.notice(arrangementID)).
		requireCDSError(t, http.StatusUnprocessableEntity, invalidArrangement, arrangementID)

	consent := consentOnTheDashboard(t, app, consentID)
	assert.Equal(t, "active", consent.Status, "the refused notice changes no consent")
	assert.Nil(t, consent.CollectionEndedAt)
}
