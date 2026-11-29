package cdrclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ErrInvalidResourceResponse is a response of a resource API that the library refuses: a different x-v, a body that
// is not JSON or a next link to a different place.
var ErrInvalidResourceResponse = errors.New("cdrclient: the resource response is not valid")

// CustomerPresent has the values of the request of the customer, for a call that the customer is present for.
type CustomerPresent struct {
	IPAddress      string
	UserAgent      string
	Accept         string
	AcceptLanguage string
}

type ResourceRequest struct {
	// BaseURI is the resourceBaseUri of the data holder brand, with no trailing slash.
	BaseURI string
	// Path is the path of the endpoint, and Route is the path with a pattern in place of each identifier, for the
	// telemetry. For example /cds-au/v1/banking/accounts/{accountId}/transactions.
	Path, Route string
	Query       url.Values
	Version     string
	// PageSize is the page-size of the first request. 0 sends no page-size.
	PageSize int
	// AuthDate is the time of the last sign-in of the customer at the software product.
	AuthDate time.Time
	// Customer is nil for a call that the customer is not present for.
	Customer *CustomerPresent
	// AccessToken gives the access token before each call. It lets the service count the calls, refresh the token
	// and limit the rate.
	AccessToken func(ctx context.Context) (string, error)
}

func (c *Client) GetPages(ctx context.Context, req ResourceRequest, page func(body []byte) error) error {
	if req.AuthDate.IsZero() {
		return errors.New("cdrclient: the resource request has no AuthDate")
	}

	header := http.Header{"X-Fapi-Auth-Date": {req.AuthDate.UTC().Format(http.TimeFormat)}}
	if req.Customer != nil {
		header.Set("x-fapi-customer-ip-address", req.Customer.IPAddress)
		header.Set("x-cds-client-headers", clientHeaders(*req.Customer))
	}

	query := url.Values{}
	maps.Copy(query, req.Query)

	if req.PageSize > 0 {
		query.Set("page-size", strconv.Itoa(req.PageSize))
	}

	base := req.BaseURI + req.Path

	target := base
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	for target != "" {
		token, err := req.AccessToken(ctx)
		if err != nil {
			return err
		}

		resp, err := c.do(ctx, call{
			method: http.MethodGet, target: target, route: req.Route, mutual: true, version: req.Version,
			bearer: token, header: header, accept: http.StatusOK,
		})
		if err != nil {
			return err
		}

		if v := resp.header.Get("x-v"); v != req.Version {
			return fmt.Errorf("%w: %s: x-v %q, requested %q", ErrInvalidResourceResponse, req.Route, v, req.Version)
		}

		var links struct {
			Links struct {
				Next string `json:"next"`
			} `json:"links"`
		}
		if err := json.Unmarshal(resp.body, &links); err != nil {
			return fmt.Errorf("%w: %s: the body is not JSON", ErrInvalidResourceResponse, req.Route)
		}

		if err := page(resp.body); err != nil {
			return err
		}

		if target, err = nextPage(base, links.Links.Next); err != nil {
			return fmt.Errorf("%w: %s: %w", ErrInvalidResourceResponse, req.Route, err)
		}
	}

	return nil
}

// clientHeaders encodes only the permitted headers, and leaves out a value with a line break, so that the value
// cannot add a different header.
func clientHeaders(customer CustomerPresent) string {
	var lines []string

	for _, h := range []struct{ name, value string }{
		{"User-Agent", customer.UserAgent}, {"Accept", customer.Accept}, {"Accept-Language", customer.AcceptLanguage},
	} {
		if h.value != "" && !strings.ContainsAny(h.value, "\r\n") {
			lines = append(lines, h.name+": "+h.value)
		}
	}

	return base64.StdEncoding.EncodeToString([]byte(strings.Join(lines, "\r\n")))
}
