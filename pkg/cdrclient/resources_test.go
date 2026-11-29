package cdrclient_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/cds"
)

const (
	bankAccountID     = "acc-7f3e1b2c-9d4a"
	transactionsPath  = "/cds-au/v1/banking/accounts/" + bankAccountID + "/transactions"
	transactionsRoute = "/cds-au/v1/banking/accounts/{accountId}/transactions"
	customerIP        = "203.0.113.24"
	customerAgent     = "Mozilla/5.0 (X11; Linux x86_64) Firefox/146.0"
)

var authDate = time.Date(2026, 11, 29, 7, 30, 15, 0, time.UTC)

func (p *participants) resourceRequest() cdrclient.ResourceRequest {
	return cdrclient.ResourceRequest{
		BaseURI: p.secure.URL, Path: transactionsPath, Route: transactionsRoute, Version: "2", PageSize: 1000,
		Query: url.Values{"oldest-time": {"2026-11-22T07:30:15Z"}}, AuthDate: authDate,
		AccessToken: func(context.Context) (string, error) { return accessToken, nil },
	}
}

func customer() *cdrclient.CustomerPresent {
	return &cdrclient.CustomerPresent{
		IPAddress: customerIP, UserAgent: customerAgent, Accept: "application/json", AcceptLanguage: "en-AU",
	}
}

// pages serves the pages of the transactions with the x-v of the request. Each page except the last has a next link
// with the number of the next page.
func (p *participants) pages(count int) {
	p.handle("GET "+transactionsPath, func(w http.ResponseWriter, r *http.Request) {
		page, err := strconv.Atoi(r.URL.Query().Get("page"))
		if err != nil {
			page = 1
		}

		links := map[string]any{"self": p.secure.URL + transactionsPath}
		if page < count {
			next := r.URL.Query()
			next.Set("page", strconv.Itoa(page+1))
			links["next"] = p.secure.URL + transactionsPath + "?" + next.Encode()
		}

		w.Header().Set("x-v", r.Header.Get("x-v"))
		jsonHandler(
			http.StatusOK,
			map[string]any{"data": map[string]any{"page": strconv.Itoa(page)}, "links": links},
		)(
			w,
			r,
		)
	})
}

func collect(t *testing.T, c *cdrclient.Client, req cdrclient.ResourceRequest) ([]string, error) {
	t.Helper()

	var pages []string

	err := c.GetPages(t.Context(), req, func(body []byte) error {
		var page struct {
			Data struct {
				Page string `json:"page"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(body, &page))

		pages = append(pages, page.Data.Page)

		return nil
	})

	return pages, err
}

// Verifies: CDRC-0001, CDRC-0090, CDRC-0092, CDRC-0093
func TestAnUnattendedResourceCallHasTheTokenTheVersionAndTheAuthDateAndNoCustomerHeader(t *testing.T) {
	p := newParticipants(t)
	p.pages(1)

	_, err := collect(t, p.client(), p.resourceRequest())
	require.NoError(t, err)

	requests := p.received(http.MethodGet, transactionsPath)
	require.Len(t, requests, 1)
	require.Len(t, requests[0].clientCertificates, 1)

	header := requests[0].header
	assert.Equal(t, "Bearer "+accessToken, header.Get("Authorization"))
	assert.Equal(t, "2", header.Get("x-v"))
	assert.Empty(t, header.Values("x-min-v"))
	assert.Equal(t, "Sun, 29 Nov 2026 07:30:15 GMT", header.Get("x-fapi-auth-date"))
	assert.Empty(t, header.Values("x-fapi-customer-ip-address"))
	assert.Empty(t, header.Values("x-cds-client-headers"))
}

// Verifies: CDRC-0092
func TestTheAuthDateIsInUTC(t *testing.T) {
	p := newParticipants(t)
	p.pages(1)

	req := p.resourceRequest()
	sydney, err := time.LoadLocation("Australia/Sydney")
	require.NoError(t, err)

	req.AuthDate = authDate.In(sydney)

	_, err = collect(t, p.client(), req)
	require.NoError(t, err)

	assert.Equal(t, "Sun, 29 Nov 2026 07:30:15 GMT",
		p.received(http.MethodGet, transactionsPath)[0].header.Get("x-fapi-auth-date"))
}

// Verifies: CDRC-0092
func TestTheLibraryRefusesAResourceRequestWithNoAuthDate(t *testing.T) {
	p := newParticipants(t)
	p.pages(1)

	req := p.resourceRequest()
	req.AuthDate = time.Time{}

	_, err := collect(t, p.client(), req)

	require.Error(t, err)
	assert.Empty(t, p.received(http.MethodGet, transactionsPath))
}

// Verifies: CDRC-0093
func TestACustomerPresentCallHasTheIPAddressAndOnlyThePermittedClientHeaders(t *testing.T) {
	p := newParticipants(t)
	p.pages(1)

	req := p.resourceRequest()
	req.Customer = customer()

	_, err := collect(t, p.client(), req)
	require.NoError(t, err)

	header := p.received(http.MethodGet, transactionsPath)[0].header
	assert.Equal(t, customerIP, header.Get("x-fapi-customer-ip-address"))

	decoded, err := base64.StdEncoding.DecodeString(header.Get("x-cds-client-headers"))
	require.NoError(t, err)
	assert.Equal(t, "User-Agent: "+customerAgent+"\r\nAccept: application/json\r\nAccept-Language: en-AU",
		string(decoded))
}

// Verifies: CDRC-0093
func TestTheClientHeadersHaveNoEmptyHeaderAndNoHeaderWithALineBreak(t *testing.T) {
	p := newParticipants(t)
	p.pages(1)

	req := p.resourceRequest()
	req.Customer = &cdrclient.CustomerPresent{
		IPAddress: customerIP, UserAgent: customerAgent, Accept: "", AcceptLanguage: "en-AU\r\nCookie: session=1",
	}

	_, err := collect(t, p.client(), req)
	require.NoError(t, err)

	decoded, err := base64.StdEncoding.DecodeString(
		p.received(http.MethodGet, transactionsPath)[0].header.Get("x-cds-client-headers"))
	require.NoError(t, err)
	assert.Equal(t, "User-Agent: "+customerAgent, string(decoded))
}

// Verifies: CDRC-0094
func TestTheLibraryGetsEachPageWithThePageSizeAndTheQueryUntilNoNextLink(t *testing.T) {
	p := newParticipants(t)
	p.pages(3)

	calls := 0
	req := p.resourceRequest()
	req.AccessToken = func(context.Context) (string, error) {
		calls++

		return accessToken, nil
	}

	pages, err := collect(t, p.client(), req)
	require.NoError(t, err)

	assert.Equal(t, []string{"1", "2", "3"}, pages)
	assert.Equal(t, 3, calls, "the library asks for the access token before each call")

	first, err := url.ParseQuery(p.received(http.MethodGet, transactionsPath)[0].query)
	require.NoError(t, err)
	assert.Equal(t, url.Values{"page-size": {"1000"}, "oldest-time": {"2026-11-22T07:30:15Z"}}, first)
}

// Verifies: CDRC-0094
func TestTheLibraryUsesTheAccessTokenOfTheHookForEachCall(t *testing.T) {
	p := newParticipants(t)
	p.pages(2)

	tokens := []string{"first-access-token", "second-access-token"}
	req := p.resourceRequest()
	req.AccessToken = func(context.Context) (string, error) {
		token := tokens[0]
		tokens = tokens[1:]

		return token, nil
	}

	_, err := collect(t, p.client(), req)
	require.NoError(t, err)

	requests := p.received(http.MethodGet, transactionsPath)
	require.Len(t, requests, 2)
	assert.Equal(t, "Bearer first-access-token", requests[0].header.Get("Authorization"))
	assert.Equal(t, "Bearer second-access-token", requests[1].header.Get("Authorization"))
}

// Verifies: CDRC-0094
func TestAnErrorOfTheTokenHookOrOfThePageStopsTheCalls(t *testing.T) {
	stop := errors.New("stop")

	t.Run("the hook", func(t *testing.T) {
		p := newParticipants(t)
		p.pages(2)

		req := p.resourceRequest()
		req.AccessToken = func(context.Context) (string, error) { return "", stop }

		_, err := collect(t, p.client(), req)

		require.ErrorIs(t, err, stop)
		assert.Empty(t, p.received(http.MethodGet, transactionsPath))
	})

	t.Run("the page", func(t *testing.T) {
		p := newParticipants(t)
		p.pages(2)

		err := p.client().GetPages(t.Context(), p.resourceRequest(), func([]byte) error { return stop })

		require.ErrorIs(t, err, stop)
		assert.Len(t, p.received(http.MethodGet, transactionsPath), 1)
	})
}

// Verifies: CDRC-0094
func TestTheLibraryRefusesANextLinkThatIsNotOnTheBaseURIOfTheFirstRequest(t *testing.T) {
	for name, next := range map[string]string{
		"a different host": "https://attacker.test" + transactionsPath + "?page=2",
		"a different path": "/cds-au/v1/banking/accounts?page=2",
	} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("GET "+transactionsPath, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(next, "/") {
					next = p.secure.URL + next
				}

				w.Header().Set("x-v", "2")
				jsonHandler(http.StatusOK, map[string]any{"data": map[string]any{}, "links": map[string]any{
					"next": next,
				}})(w, r)
			})

			_, err := collect(t, p.client(), p.resourceRequest())

			require.ErrorIs(t, err, cdrclient.ErrInvalidResourceResponse)
			assert.Len(t, p.received(http.MethodGet, transactionsPath), 1)
		})
	}
}

// Verifies: CDRC-0095
func TestTheLibraryRefusesAResponseWithADifferentVersion(t *testing.T) {
	for name, version := range map[string]string{"a different version": "1", "no version": ""} {
		t.Run(name, func(t *testing.T) {
			p := newParticipants(t)
			p.handle("GET "+transactionsPath, func(w http.ResponseWriter, r *http.Request) {
				if version != "" {
					w.Header().Set("x-v", version)
				}

				jsonHandler(http.StatusOK, map[string]any{"data": map[string]any{}, "links": map[string]any{}})(w, r)
			})

			pages, err := collect(t, p.client(), p.resourceRequest())

			require.ErrorIs(t, err, cdrclient.ErrInvalidResourceResponse)
			assert.Empty(t, pages)
		})
	}
}

// Verifies: CDRC-0094
func TestTheLibraryRefusesAPageThatIsNotJSON(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+transactionsPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("x-v", "2")
		_, _ = w.Write([]byte("not json"))
	})

	_, err := collect(t, p.client(), p.resourceRequest())

	require.ErrorIs(t, err, cdrclient.ErrInvalidResourceResponse)
}

// Verifies: CDRC-0096
func TestTheLibraryGivesTheStatusAndTheCodeOfEachErrorOfAResourceAPI(t *testing.T) {
	p := newParticipants(t)
	p.handle("GET "+transactionsPath, jsonHandler(http.StatusForbidden, map[string]any{"errors": []map[string]any{
		{"code": cds.RevokedConsent.Code, "title": "Consent Is Revoked", "detail": bankAccountID},
		{"code": "urn:au-cds:error:cds-all:Authorisation/" + strings.Repeat("A", 100), "title": "Too long"},
		{"code": "a code with " + accessToken, "title": "Not a CDS code"},
	}}))

	_, err := collect(t, p.client(), p.resourceRequest())

	var responseErr *cdrclient.ResponseError
	require.ErrorAs(t, err, &responseErr)
	assert.Equal(t, http.StatusForbidden, responseErr.Status)
	assert.Equal(t, transactionsRoute, responseErr.Route)
	assert.Equal(t, []string{cds.RevokedConsent.Code}, responseErr.Codes)
	assert.NotContains(t, err.Error(), bankAccountID)
	assert.NotContains(t, err.Error(), accessToken)
}
