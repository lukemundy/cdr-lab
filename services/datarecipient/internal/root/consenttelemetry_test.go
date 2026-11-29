package root

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/pkg/platform/email/emailtest"
	"github.com/lukemundy/cdr-lab/pkg/platform/httpserver"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/bankdata"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/memberstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// The values of the fake bank are invented, with values that a span has no other reason to contain.
const (
	flowBankBrandID  = "d7385786-d8b1-4d4b-bb80-b21616df1a4d"
	flowClientID     = "client-of-fernleaf-at-wattle"
	flowCode         = "code-quokkaword"
	flowAccessToken  = "access-numbatword"
	flowRefreshToken = "refresh-bilbyword"
	// flowRefreshedToken is the access token of a refresh.
	flowRefreshedToken = "access-dunnartword"
	flowArrangementID  = "8c4e1f2a-6b3d-4e5f-9a0b-7c6d5e4f3a2b"
	// flowClientIP is the address of the browser of the member in the requests of the flow.
	flowClientIP = "198.51.100.77"
	// The collected data of the fake bank.
	flowAccountID   = "acc-wombatword"
	flowDescription = "Echidna Espresso Bar"
	flowAmount      = "-4321.87"
	flowBalance     = "98765.43"
)

// fakeBank is a data holder with the endpoints of a flow on one TLS server. It keeps the state and the nonce of the
// last pushed request, and the code verifier of the last token request.
type fakeBank struct {
	t      *testing.T
	server *httptest.Server
	key    authserver.SigningKey

	mu                     sync.Mutex
	state, nonce, verifier string
}

func newFakeBank(t *testing.T) *fakeBank {
	t.Helper()

	key, err := authserver.NewSigningKey()
	require.NoError(t, err)

	b := &fakeBank{t: t, key: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeBankJSON(w, http.StatusOK, map[string]any{
			"issuer": b.server.URL, "jwks_uri": b.server.URL + "/jwks",
			"authorization_endpoint":                b.server.URL + "/authorize",
			"pushed_authorization_request_endpoint": b.server.URL + "/par",
			"token_endpoint":                        b.server.URL + "/token",
			"cdr_arrangement_revocation_endpoint":   b.server.URL + "/arrangements/revoke",
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		writeBankJSON(w, http.StatusOK, authserver.PublicJWKS([]authserver.SigningKey{key}))
	})
	mux.HandleFunc("POST /par", b.par)
	mux.HandleFunc("POST /token", b.token)
	mux.HandleFunc("POST /arrangements/revoke", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	resource := func(path string, data map[string]any) {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("x-v", r.Header.Get("x-v"))
			writeBankJSON(w, http.StatusOK, map[string]any{"data": data, "links": map[string]any{}})
		})
	}
	resource("/cds-au/v1/banking/accounts", map[string]any{"accounts": []map[string]any{{
		"accountId": flowAccountID, "displayName": "Everyday", "productCategory": "TRANS_AND_SAVINGS_ACCOUNTS",
	}}})
	resource("/cds-au/v1/banking/accounts/balances", map[string]any{"balances": []map[string]any{{
		"accountId": flowAccountID, "currentBalance": flowBalance, "availableBalance": flowBalance,
	}}})
	resource("/cds-au/v1/banking/accounts/"+flowAccountID+"/transactions", map[string]any{
		"transactions": []map[string]any{{
			"transactionId": "t-1", "status": "POSTED", "description": flowDescription, "amount": flowAmount,
			"postingDateTime": time.Now().Add(-time.Hour).UTC().Format(time.RFC3339),
		}},
	})

	b.server = httptest.NewUnstartedServer(mux)
	b.server.TLS = &tls.Config{ClientAuth: tls.RequestClientCert, MinVersion: tls.VersionTLS12}
	b.server.StartTLS()
	t.Cleanup(b.server.Close)

	return b
}

func writeBankJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (b *fakeBank) par(w http.ResponseWriter, r *http.Request) {
	var claims struct {
		State string `json:"state"`
		Nonce string `json:"nonce"`
	}

	parsed, err := jwt.ParseSigned(r.FormValue("request"), []jose.SignatureAlgorithm{jose.PS256})
	if err == nil {
		err = parsed.UnsafeClaimsWithoutVerification(&claims)
	}

	if err != nil {
		writeBankJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_request_object"})
		return
	}

	b.mu.Lock()
	b.state, b.nonce = claims.State, claims.Nonce
	b.mu.Unlock()

	writeBankJSON(w, http.StatusCreated, map[string]any{
		"request_uri": "urn:ietf:params:oauth:request_uri:wombatword", "expires_in": 90,
	})
}

func (b *fakeBank) token(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("grant_type") == "refresh_token" {
		writeBankJSON(w, http.StatusOK, map[string]any{
			"access_token": flowRefreshedToken, "expires_in": 300, "token_type": "Bearer",
		})

		return
	}

	b.mu.Lock()
	b.verifier = r.FormValue("code_verifier")
	nonce := b.nonce
	b.mu.Unlock()

	now := time.Now()
	writeBankJSON(w, http.StatusOK, map[string]any{
		"access_token": flowAccessToken, "refresh_token": flowRefreshToken, "expires_in": 300,
		"token_type": "Bearer", "cdr_arrangement_id": flowArrangementID,
		"id_token": b.sign(map[string]any{
			"iss": b.server.URL, "sub": "pairwise-subject", "aud": flowClientID, "iat": now.Unix(),
			"exp": now.Add(10 * time.Minute).Unix(), "nonce": nonce, "acr": "urn:cds.au:cdr:2",
		}),
	})
}

func (b *fakeBank) sign(claims map[string]any) string {
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.PS256, Key: jose.JSONWebKey{Key: b.key.Key, KeyID: b.key.ID}},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	require.NoError(b.t, err)

	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	require.NoError(b.t, err)

	return token
}

// response is the JARM response of the bank to the redirect URI, with the code of the flow.
func (b *fakeBank) response() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.sign(map[string]any{
		"iss": b.server.URL, "aud": flowClientID, "exp": time.Now().Add(10 * time.Minute).Unix(),
		"state": b.state, "code": flowCode,
	})
}

// cdrClient trusts only the certificate of the fake bank, for the mTLS calls and for the TLS calls.
func (b *fakeBank) cdrClient() *cdrclient.Client {
	b.t.Helper()

	trust := x509.NewCertPool()
	trust.AddCert(b.server.Certificate())

	signingKey, err := authserver.NewSigningKey()
	require.NoError(b.t, err)

	client, err := cdrclient.New(cdrclient.Config{
		SoftwareProductID: testSoftwareProductID, DataRecipientBrandID: testBrandID,
		RegisterPublicBaseURI: "https://register.example:8081", RegisterSecureBaseURI: "https://register.example:8083",
		SigningKeys: []authserver.SigningKey{signingKey}, ClientCertificate: selfSignedCertificate(b.t),
		CDRCAs: trust, PublicRoots: trust,
	})
	require.NoError(b.t, err)

	return client
}

type fixedCertificate struct{ cert tls.Certificate }

func (f fixedCertificate) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return &f.cert, nil
}

func selfSignedCertificate(t *testing.T) fixedCertificate {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fernleaf client"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)

	return fixedCertificate{cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}}
}

// flowRegister gives the fake bank as the only bank of the Register.
type flowRegister struct{ issuer string }

func (f flowRegister) Banks(context.Context) ([]domain.Bank, error) {
	return []domain.Bank{{
		BrandID: flowBankBrandID, Name: "Wattle Bank", Issuer: f.issuer, ResourceBaseURI: f.issuer, Status: "ACTIVE",
		Industries: []string{"banking"},
	}}, nil
}

func (flowRegister) RecipientBaseURI(context.Context) (string, error) { return noticeBaseURI, nil }

func (flowRegister) DataRecipients(context.Context) ([]app.DataRecipient, error) {
	//nolint:gosec // G101 reads the field AccreditationNumber as a credential
	return []app.DataRecipient{{AccreditationNumber: "ADR-FRN-0001", BrandIDs: []string{testBrandID}}}, nil
}

type fixedRegistration struct{}

func (fixedRegistration) Ensure(context.Context, domain.Bank) (string, error) {
	return flowClientID, nil
}

// firstRuns keeps the first runs that the projection inserts. A second insert for a consent inserts nothing, as the
// unique job of collectionjobs does, for example after the record of the CDR receipt.
type firstRuns struct {
	mu       sync.Mutex
	requests []app.CollectionRequest
}

func (f *firstRuns) InsertFirstRunTx(
	_ context.Context, _ pgx.Tx, consentID string, customer *cdrclient.CustomerPresent,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if slices.ContainsFunc(f.requests, func(r app.CollectionRequest) bool { return r.ConsentID == consentID }) {
		return nil
	}

	f.requests = append(f.requests, app.CollectionRequest{
		ConsentID: consentID, Trigger: domain.TriggerFirst, Customer: customer,
	})

	return nil
}

// webAppWithBank gives the web app listener with the consents of a database, and the fake bank as the only bank. It
// also gives the collection runs and the first runs that the projection inserts.
func webAppWithBank(
	t *testing.T, server *emailtest.Server, bank *fakeBank,
) (httpserver.Listener, app.Collections, *firstRuns) {
	t.Helper()

	setServe(t)
	t.Setenv("SMTP_ADDRESS", server.Address)

	cfg, err := loadConfig()
	require.NoError(t, err)

	pool := databasetest.New(t)
	require.NoError(t, migrate(t.Context(), pool))

	cases, err := newUseCases(pool, cfg)
	require.NoError(t, err)

	participation := app.NewParticipation(flowRegister{issuer: bank.server.URL}, testBrandID, time.Hour)
	require.NoError(t, participation.Refresh(t.Context()))

	store := consentstore.New(pool)
	runs := &firstRuns{}
	events := eventstore.New(pool, consentstore.Projections(runs)...)
	cdr := bank.cdrClient()
	receipts := newNotifications(pool, cfg, events, participation, cases.mailer)
	ports := readyParticipant
	ports.Banks = app.BankSelection{Participation: participation, Logos: app.NewBankLogos(nil)}
	ports.Consents = app.Consents{
		Store: events, Flows: store, Tokens: store, Connections: store,
		Banks: participation, Registrations: fixedRegistration{}, CDR: cdr, Receipts: receipts,
		RedirectURI: cfg.webAppBaseURI + callbackPath, NewID: uuid.NewString, Now: time.Now,
	}
	collections := app.Collections{
		Store: events, Banks: participation, Registrations: fixedRegistration{}, Tokens: store, Refresher: cdr,
		SignIns: memberstore.New(pool), Bank: bankdata.Client{CDR: cdr}, Collected: store, Now: time.Now,
		Wait: wait,
	}
	ports.Withdrawals = app.ConsentEnds{
		Store: events, Ends: store, Flows: store, Banks: participation, Registrations: fixedRegistration{},
		CDR: cdr, Receipts: receipts, Now: time.Now,
	}

	got, err := listeners(pool, cfg, testCertificates(t, cfg), ui, cases, ports)
	require.NoError(t, err)

	return got[1], collections, runs
}

// callFrom is call with the address of the browser of the member as the peer.
func callFrom(
	t *testing.T, listener httpserver.Listener, method, path, body string, status int, cookie *http.Cookie,
) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, "https://"+webAppHost+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = flowClientIP + ":50123"
	req.AddCookie(cookie)

	rec := httptest.NewRecorder()
	listener.Handler.ServeHTTP(rec, req)
	require.Equal(t, status, rec.Code, "%s %s: %s", method, path, rec.Body.String())

	return rec
}

func jsonField(t *testing.T, rec *httptest.ResponseRecorder, name string) string {
	t.Helper()

	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	value, ok := body[name].(string)
	require.True(t, ok, "%s in %s", name, rec.Body.String())

	return value
}

// assertClientIPOnlyAsThePeer permits the client IP address only in the attributes of the peer of an HTTP server
// span, which ADR 0006 permits.
func assertClientIPOnlyAsThePeer(t *testing.T, spans *tracetest.SpanRecorder, ip string) {
	t.Helper()

	for _, span := range spans.Ended() {
		for _, a := range span.Attributes() {
			if a.Key == "client.address" || a.Key == "network.peer.address" {
				continue
			}

			assert.NotContains(t, a.Value.String(), ip, "%s: %s", span.Name(), a.Key)
		}
	}
}

// Verifies: DR-0002, DR-0003, DR-0018, DR-0019, DR-1115, DR-1195, DR-1300, CDRC-0102
func TestAFlowAndItsCollectionRunsPutNoTokenCodeCDRDataOrSecretInTheSpansMetricsOrLogs(t *testing.T) {
	spans, metrics, logs := recordTelemetry(t)
	server := emailtest.NewServer(t)
	bank := newFakeBank(t)
	web, collections, firstRuns := webAppWithBank(t, server, bank)

	const (
		address = "Wallaroo.Antechinus@Mail.test"
		chosen  = "quokka numbat potoroo"
	)

	postJSON(t, web, "/api/sign-ups", `{"email": "`+address+`"}`, http.StatusAccepted)
	postJSON(t, web, "/api/sign-ups/verification",
		`{"token": "`+verificationToken(t, server)+`", "password": "`+chosen+`"}`, http.StatusNoContent)

	session := call(t, web, http.MethodPost, "/api/session", signInBody(address, chosen), http.StatusNoContent).
		Result().Cookies()[0]
	call(t, web, http.MethodPut, "/api/member-details", `{"givenNames": "Alex", "familyName": "Citizen",
		"oneName": false, "dateOfBirth": "1990-03-15", "mobileNumber": "0412 345 678", "unit": "",
		"streetNumber": "12", "streetName": "Example Street", "suburb": "Sampletown", "state": "NSW",
		"postcode": "2000"}`, http.StatusNoContent, session)

	consentID := jsonField(t, callFrom(t, web, http.MethodPost, "/api/consents", `{"bankBrandId": "`+
		flowBankBrandID+`", "transactions": true, "sharingPeriodDays": 90, "consentVersion": 3}`,
		http.StatusCreated, session), "consentId")
	authorise := jsonField(t, callFrom(t, web, http.MethodPost, "/api/consents/"+consentID+"/authorisation", "",
		http.StatusOK, session), "authorisationUrl")
	requestURI := mustQuery(t, authorise, "request_uri")

	response := bank.response()
	result := callFrom(t, web, http.MethodPost, "/api/authorisation-responses", `{"response": "`+response+`"}`,
		http.StatusOK, session)
	assert.Equal(t, "connected", jsonField(t, result, "outcome"))
	callFrom(t, web, http.MethodGet, "/api/connections", "", http.StatusOK, session)

	bank.mu.Lock()
	state, nonce, verifier := bank.state, bank.nonce, bank.verifier
	bank.mu.Unlock()

	require.NotEmpty(t, verifier, "the bank got the token request")

	require.Len(t, firstRuns.requests, 1)
	first, err := collections.Run(t.Context(), firstRuns.requests[0])
	require.NoError(t, err)
	assert.Equal(t, app.CollectionSucceeded, first.Outcome)

	scheduled, err := collections.Run(t.Context(), app.CollectionRequest{
		ConsentID: consentID, Trigger: domain.TriggerScheduled,
	})
	require.NoError(t, err)
	assert.Equal(t, app.CollectionSucceeded, scheduled.Outcome)

	var list struct {
		Connections []struct {
			Accounts []struct {
				AccountID string `json:"accountId"`
			} `json:"accounts"`
		} `json:"connections"`
	}
	require.NoError(t, json.Unmarshal(
		callFrom(t, web, http.MethodGet, "/api/connections", "", http.StatusOK, session).Body.Bytes(), &list))
	require.Len(t, list.Connections, 1)
	require.Len(t, list.Connections[0].Accounts, 1)

	accountPath := "/api/accounts/" + list.Connections[0].Accounts[0].AccountID
	account := callFrom(t, web, http.MethodGet, accountPath, "", http.StatusOK, session)
	assert.Contains(t, account.Body.String(), flowBalance, "the page of the account has the collected data")
	transactions := callFrom(t, web, http.MethodGet, accountPath+"/transactions", "", http.StatusOK, session)
	assert.Contains(t, transactions.Body.String(), flowDescription)

	callFrom(t, web, http.MethodPost, "/api/consents/"+consentID+"/withdrawal", "", http.StatusNoContent, session)

	assertNoSecretInTelemetry(t, spans, metrics, logs, []string{
		flowCode, flowAccessToken, flowRefreshToken, flowArrangementID, state, nonce, verifier, requestURI,
		response, flowClientID, flowRefreshedToken, flowAccountID, flowDescription, flowAmount, flowBalance,
		address, strings.ToLower(address),
	})

	var names []string
	for _, span := range spans.Ended() {
		names = append(names, span.Name())
	}

	assert.Subset(t, names, []string{
		"POST /par", "GET /jwks", "POST /token", "GET /cds-au/v1/banking/accounts", "send notification",
		"GET /cds-au/v1/banking/accounts/balances", "GET /cds-au/v1/banking/accounts/{accountId}/transactions",
		"GET /api/accounts/{accountId}", "GET /api/accounts/{accountId}/transactions",
		"POST /arrangements/revoke", "POST /api/consents/{consentId}/withdrawal",
	}, "the client spans of the flow, of the runs and of the withdrawal, and the server spans of the web app")
	assert.NotContains(t, logs.String(), flowClientIP)
	assertClientIPOnlyAsThePeer(t, spans, flowClientIP)
}

func mustQuery(t *testing.T, rawURL, name string) string {
	t.Helper()

	u, err := url.Parse(rawURL)
	require.NoError(t, err)

	value := u.Query().Get(name)
	require.NotEmpty(t, value, rawURL)

	return value
}
