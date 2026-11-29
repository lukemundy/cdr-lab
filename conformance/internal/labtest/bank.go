package labtest

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The suite calls the operator interface of the data holder only to set up a state for a test of the CDR, and the
// data holder tests the interface itself. All customer, account and transaction data of the tests is invented.

type BankCustomer struct {
	CustomerNumber string        `json:"customerNumber"`
	FirstName      string        `json:"firstName,omitempty"`
	LastName       string        `json:"lastName"`
	EmailAddress   string        `json:"emailAddress"`
	Accounts       []BankAccount `json:"accounts,omitempty"`
}

// BankCustomerRequest has no customer number, because the data holder creates it.
type BankCustomerRequest struct {
	FirstName    string `json:"firstName,omitempty"`
	LastName     string `json:"lastName"`
	EmailAddress string `json:"emailAddress"`
}

// BankAccount has no AccountID in a request, because the data holder creates it.
type BankAccount struct {
	AccountID       string `json:"accountId,omitempty"`
	DisplayName     string `json:"displayName"`
	ProductCategory string `json:"productCategory"`
	ProductName     string `json:"productName"`
	BSB             string `json:"bsb"`
	AccountNumber   string `json:"accountNumber"`
	CreditLimit     string `json:"creditLimit,omitempty"`
	// OpenStatus is only in a response, because the data holder sets it.
	OpenStatus string `json:"openStatus,omitempty"`
}

// BankTransaction has no TransactionID in a request, because the data holder creates it.
type BankTransaction struct {
	TransactionID     string         `json:"transactionId,omitempty"`
	Type              string         `json:"type"`
	Status            string         `json:"status"`
	Description       string         `json:"description"`
	Amount            string         `json:"amount"`
	Reference         string         `json:"reference"`
	PostingDateTime   string         `json:"postingDateTime,omitempty"`
	ExecutionDateTime string         `json:"executionDateTime,omitempty"`
	ExtendedData      map[string]any `json:"extendedData,omitempty"`
}

type BankArrangement struct {
	ArrangementID string     `json:"arrangementId"`
	SoftwareID    string     `json:"softwareId"`
	ClientName    string     `json:"clientName"`
	Scopes        []string   `json:"scopes"`
	AccountIDs    []string   `json:"accountIds"`
	ConfirmedAt   time.Time  `json:"confirmedAt"`
	SharingEndsAt time.Time  `json:"sharingEndsAt"`
	EndedAt       *time.Time `json:"endedAt"`
	EndReason     string     `json:"endReason"`
	NoticeStatus  string     `json:"noticeStatus"`
}

type BankReply struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r BankReply) Decode(t *testing.T, into any) {
	t.Helper()
	assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
	require.NoError(t, json.Unmarshal(r.Body, into), string(r.Body))
}

// OperateBank sends a request to the operator interface of the default preset brand of the data holder.
func OperateBank(t *testing.T, method, path string, body any) BankReply {
	t.Helper()

	var encoded []byte

	if body != nil {
		var err error

		encoded, err = json.Marshal(body)
		require.NoError(t, err)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, Env(t, "DATAHOLDER_INTERNAL_URL")+path,
		bytes.NewReader(encoded))
	require.NoError(t, err)

	req.Header.Set("Authorization", "Bearer "+Env(t, "DATAHOLDER_OPERATOR_TOKEN"))
	resp, err := Client(t).Do(req)
	require.NoError(t, err)

	defer func() { _ = resp.Body.Close() }()

	replyBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return BankReply{Status: resp.StatusCode, Header: resp.Header, Body: replyBody}
}

func BankAccountsPath(customerNumber string) string {
	return "/v1/customers/" + customerNumber + "/accounts"
}

func BankTransactionsPath(customerNumber, accountID string) string {
	return BankAccountsPath(customerNumber) + "/" + accountID + "/transactions"
}

func BankArrangementsPath(customerNumber string) string {
	return "/v1/customers/" + customerNumber + "/arrangements"
}

// WithdrawBankArrangement withdraws the authorisation at the bank, as the customer asks the bank to.
func WithdrawBankArrangement(t *testing.T, customerNumber, arrangementID string) BankReply {
	t.Helper()

	return OperateBank(t, http.MethodPost, BankArrangementsPath(customerNumber)+"/"+arrangementID+"/withdraw", nil)
}

func CreateBankCustomer(t *testing.T, customer BankCustomerRequest) BankCustomer {
	t.Helper()

	return create[BankCustomer](t, "/v1/customers", customer)
}

func CreateBankAccount(t *testing.T, customerNumber string, account BankAccount) BankAccount {
	t.Helper()

	return create[BankAccount](t, BankAccountsPath(customerNumber), account)
}

func CreateBankTransaction(
	t *testing.T,
	customerNumber, accountID string,
	transaction BankTransaction,
) BankTransaction {
	t.Helper()

	return create[BankTransaction](t, BankTransactionsPath(customerNumber, accountID), transaction)
}

func create[T any](t *testing.T, path string, body any) T {
	t.Helper()

	reply := OperateBank(t, http.MethodPost, path, body)
	require.Equal(t, http.StatusCreated, reply.Status, string(reply.Body))

	var created T
	reply.Decode(t, &created)

	return created
}

func BankArrangements(t *testing.T, customerNumber string) []BankArrangement {
	t.Helper()

	reply := OperateBank(t, http.MethodGet, BankArrangementsPath(customerNumber), nil)
	require.Equal(t, http.StatusOK, reply.Status, string(reply.Body))

	var arrangements []BankArrangement
	reply.Decode(t, &arrangements)

	return arrangements
}
