package bankdata_test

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
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/bankdata"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const bankAccountID = "acc-7f3e1b2c"

var signedIn = time.Date(2026, 11, 29, 7, 30, 0, 0, time.UTC)

// bank serves the resource APIs with the bodies of the test, and keeps the query and the x-v of each request.
type bank struct {
	server *httptest.Server

	mu       sync.Mutex
	bodies   map[string]any
	requests []*http.Request
}

func newBank(t *testing.T, bodies map[string]any) *bank {
	t.Helper()

	b := &bank{bodies: bodies}
	b.server = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.mu.Lock()
		b.requests = append(b.requests, r)
		body, ok := b.bodies[r.URL.Path]
		b.mu.Unlock()

		if !ok {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-v", r.Header.Get("x-v"))
		_ = json.NewEncoder(w).Encode(body)
	}))
	b.server.TLS = &tls.Config{ClientAuth: tls.RequestClientCert, MinVersion: tls.VersionTLS12}
	b.server.StartTLS()
	t.Cleanup(b.server.Close)

	return b
}

func (b *bank) client(t *testing.T) bankdata.Client {
	t.Helper()

	trust := x509.NewCertPool()
	trust.AddCert(b.server.Certificate())

	signingKey, err := authserver.NewSigningKey()
	require.NoError(t, err)

	cdr, err := cdrclient.New(cdrclient.Config{
		SoftwareProductID: "6b1f1a54-2f37", DataRecipientBrandID: "dbf04ed4-2e24",
		RegisterPublicBaseURI: "https://register.example:8081", RegisterSecureBaseURI: "https://register.example:8083",
		SigningKeys: []authserver.SigningKey{signingKey}, ClientCertificate: clientCertificate(t),
		CDRCAs: trust, PublicRoots: trust,
	})
	require.NoError(t, err)

	return bankdata.Client{CDR: cdr}
}

func (b *bank) call() app.BankCall {
	return app.BankCall{
		ResourceBaseURI: b.server.URL, AuthDate: signedIn,
		AccessToken: func(context.Context) (string, error) { return "access-token", nil },
	}
}

func (b *bank) request(path string) *http.Request {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, r := range b.requests {
		if r.URL.Path == path {
			return r
		}
	}

	return nil
}

type certificate struct{ cert tls.Certificate }

func (c certificate) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	return &c.cert, nil
}

func clientCertificate(t *testing.T) certificate {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test client"},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)

	return certificate{cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}}
}

func page(data map[string]any) map[string]any {
	return map[string]any{"data": data, "links": map[string]any{}, "meta": map[string]any{}}
}

const transactionsPath = "/cds-au/v1/banking/accounts/" + bankAccountID + "/transactions"

// Verifies: DR-1010
func TestTheAdapterGetsTheAccountsTheBalancesAndTheTransactionsWithTheVersionsAndThePageSize(t *testing.T) {
	b := newBank(t, map[string]any{
		"/cds-au/v1/banking/accounts": page(map[string]any{"accounts": []map[string]any{{
			"accountId": bankAccountID, "displayName": "Everyday", "productCategory": "TRANS_AND_SAVINGS_ACCOUNTS",
			"maskedNumber": "xxxx1234",
		}}}),
		"/cds-au/v1/banking/accounts/balances": page(map[string]any{"balances": []map[string]any{{
			"accountId": bankAccountID, "currentBalance": "1520.35", "availableBalance": "1500.00",
		}}}),
		transactionsPath: page(map[string]any{"transactions": []map[string]any{
			{
				"transactionId": "t-1", "status": "POSTED", "description": "Corner Coffee", "amount": "-4.50",
				"postingDateTime": "2026-11-28T01:00:00Z", "executionDateTime": "2026-11-27T23:00:00Z",
			},
			{
				"status": "PENDING", "description": "Fuel", "amount": "-60.00", "currency": "AUD",
				"executionDateTime": "2026-11-28T09:15:00+11:00",
			},
		}}),
	})
	c := b.client(t)

	accounts, err := c.Accounts(t.Context(), b.call())
	require.NoError(t, err)
	assert.Equal(t, []domain.Account{{
		BankAccountID: bankAccountID, DisplayName: "Everyday", ProductCategory: "TRANS_AND_SAVINGS_ACCOUNTS",
	}}, accounts)

	balances, err := c.Balances(t.Context(), b.call())
	require.NoError(t, err)
	assert.Equal(t, []domain.Balance{{
		BankAccountID: bankAccountID, CurrentBalance: "1520.35", AvailableBalance: "1500.00", Currency: "AUD",
	}}, balances)

	transactions, err := c.Transactions(t.Context(), b.call(), bankAccountID, time.Time{})
	require.NoError(t, err)
	require.Len(t, transactions, 2)
	assert.Equal(t, domain.Transaction{
		BankAccountID: bankAccountID, TransactionID: "t-1", Status: "POSTED", Description: "Corner Coffee",
		Amount: "-4.50", Currency: "AUD", PostingDateTime: time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC),
		ExecutionDateTime: time.Date(2026, 11, 27, 23, 0, 0, 0, time.UTC),
	}, transactions[0])
	assert.True(t, time.Date(2026, 11, 27, 22, 15, 0, 0, time.UTC).Equal(transactions[1].EffectiveTime()))

	for path, version := range map[string]string{
		"/cds-au/v1/banking/accounts": "3", "/cds-au/v1/banking/accounts/balances": "2", transactionsPath: "2",
	} {
		r := b.request(path)
		require.NotNil(t, r, path)
		assert.Equal(t, version, r.Header.Get("x-v"), path)
		assert.Equal(t, "1000", r.URL.Query().Get("page-size"), path)
	}

	assert.Empty(t, b.request(transactionsPath).URL.Query().Get("oldest-time"), "the default window")
}

// Verifies: DR-1012
func TestALaterWindowHasTheOldestTime(t *testing.T) {
	b := newBank(t, map[string]any{transactionsPath: page(map[string]any{"transactions": []any{}})})

	oldest := time.Date(2026, 11, 22, 8, 0, 0, 0, time.FixedZone("AEDT", 11*60*60))
	_, err := b.client(t).Transactions(t.Context(), b.call(), bankAccountID, oldest)

	require.NoError(t, err)
	assert.Equal(t, "2026-11-21T21:00:00Z", b.request(transactionsPath).URL.Query().Get("oldest-time"))
}

// Verifies: DR-1016
func TestDataThatTheDataRecipientCannotStoreIsAResponseThatIsNotValid(t *testing.T) {
	for name, body := range map[string]map[string]any{
		"an account with no display name": {"/cds-au/v1/banking/accounts": page(map[string]any{
			"accounts": []map[string]any{{"accountId": bankAccountID, "productCategory": "CRED_AND_CHRG_CARDS"}},
		})},
		"a balance that is not an amount": {"/cds-au/v1/banking/accounts/balances": page(map[string]any{
			"balances": []map[string]any{{
				"accountId": bankAccountID, "currentBalance": "lots", "availableBalance": "1.00",
			}},
		})},
		"a transaction with no time": {transactionsPath: page(map[string]any{
			"transactions": []map[string]any{{"status": "PENDING", "description": "Fuel", "amount": "-60.00"}},
		})},
		"a transaction with a time that is not valid": {transactionsPath: page(map[string]any{
			"transactions": []map[string]any{{
				"status": "POSTED", "description": "Fuel", "amount": "-60.00", "postingDateTime": "yesterday",
			}},
		})},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBank(t, body)
			c := b.client(t)

			var err error

			for path := range body {
				switch path {
				case "/cds-au/v1/banking/accounts":
					_, err = c.Accounts(t.Context(), b.call())
				case "/cds-au/v1/banking/accounts/balances":
					_, err = c.Balances(t.Context(), b.call())
				default:
					_, err = c.Transactions(t.Context(), b.call(), bankAccountID, time.Time{})
				}
			}

			require.ErrorIs(t, err, app.ErrResponseNotValid)
			assert.NotContains(t, err.Error(), bankAccountID)
		})
	}
}
