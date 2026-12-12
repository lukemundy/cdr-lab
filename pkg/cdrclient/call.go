package cdrclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

// ResponseError is a response with a status that the call does not accept. It has no body, because a body can
// contain a token or CDR data.
type ResponseError struct {
	Route  string
	Status int
	// Code is the OAuth error code from the body, or empty.
	Code string
	// Codes are the CDS error codes from a resource API's body, for example
	// urn:au-cds:error:cds-all:Authorisation/RevokedConsent.
	Codes []string
}

func (e *ResponseError) Error() string {
	text := fmt.Sprintf("cdrclient: %s: status %d", e.Route, e.Status)
	if e.Code != "" {
		text += ", error " + e.Code
	}

	if len(e.Codes) > 0 {
		text += ", errors " + strings.Join(e.Codes, " ")
	}

	return text
}

var errBodyTooLarge = errors.New("cdrclient: the response body is larger than 10 MiB")

type call struct {
	method string
	// target is the full URL. route is its path with a pattern in place of each identifier, for the telemetry.
	target, route string
	mutual        bool
	version       string
	bearer        string
	header        http.Header
	contentType   string
	body          []byte
	// accept is the status of a success. Each other status is a ResponseError.
	accept int
}

type response struct {
	header http.Header
	body   []byte
}

type routeKey struct{}

func (c *Client) do(ctx context.Context, cl call) (response, error) {
	var body io.Reader
	if cl.body != nil {
		body = bytes.NewReader(cl.body)
	}

	req, err := http.NewRequestWithContext(context.WithValue(ctx, routeKey{}, cl.route), cl.method, cl.target, body)
	if err != nil {
		return response{}, err
	}

	maps.Copy(req.Header, cl.header)

	req.Header.Set("x-fapi-interaction-id", uuid.NewString())

	if cl.version != "" {
		req.Header.Set("x-v", cl.version)
	}

	if cl.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+cl.bearer)
	}

	if cl.contentType != "" {
		req.Header.Set("Content-Type", cl.contentType)
	}

	client := c.public
	if cl.mutual {
		client = c.mutual
	}

	resp, err := client.Do(req)
	if err != nil {
		return response{}, fmt.Errorf("cdrclient: %s: %w", cl.route, err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
	if err != nil {
		return response{}, fmt.Errorf("cdrclient: %s: %w", cl.route, err)
	}

	if len(data) > maxResponseBody {
		return response{}, fmt.Errorf("%s: %w", cl.route, errBodyTooLarge)
	}

	if resp.StatusCode != cl.accept {
		var body struct {
			Error  string `json:"error"`
			Errors []struct {
				Code string `json:"code"`
			} `json:"errors"`
		}

		_ = json.Unmarshal(data, &body)

		var codes []string

		for _, e := range body.Errors {
			if cdsErrorCode.MatchString(e.Code) {
				codes = append(codes, e.Code)
			}
		}

		return response{}, &ResponseError{
			Route: cl.route, Status: resp.StatusCode, Code: oauthCode(body.Error), Codes: codes,
		}
	}

	return response{header: resp.Header, body: data}, nil
}

// cdsErrorCode is the format of a code in the CDS error list, so that the error text cannot carry other data from the
// response.
var cdsErrorCode = regexp.MustCompile(`^urn:au-cds:error:[a-z-]{1,32}:[A-Za-z]{1,32}/[A-Za-z]{1,64}$`)

// oauthCode keeps only a value made of the characters of an OAuth error code, so that the error text cannot carry other
// data from the response.
func oauthCode(value string) string {
	if len(value) > 64 || strings.ContainsFunc(value, func(r rune) bool {
		return r != '_' && (r < 'a' || r > 'z')
	}) {
		return ""
	}

	return value
}

// annotate runs inside the client span of otelhttp. It gives the span the route in place of the path, and no query.
type annotate struct{ next http.RoundTripper }

func (a annotate) RoundTrip(req *http.Request) (*http.Response, error) {
	span := trace.SpanFromContext(req.Context())
	route, _ := req.Context().Value(routeKey{}).(string)

	span.SetName(req.Method + " " + route)
	span.SetAttributes(
		semconv.HTTPRoute(route),
		semconv.URLFull(req.URL.Scheme+"://"+req.URL.Host+route),
		attribute.StringSlice("http.request.header.x-fapi-interaction-id",
			[]string{req.Header.Get("x-fapi-interaction-id")}),
	)

	if v := req.Header.Get("x-v"); v != "" {
		span.SetAttributes(attribute.StringSlice("http.request.header.x-v", []string{v}))
	}

	return a.next.RoundTrip(req)
}
