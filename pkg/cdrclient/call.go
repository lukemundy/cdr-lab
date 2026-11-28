package cdrclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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
	// Code is the OAuth error code of the body, or empty.
	Code string
}

func (e *ResponseError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("cdrclient: %s: status %d", e.Route, e.Status)
	}

	return fmt.Sprintf("cdrclient: %s: status %d, error %s", e.Route, e.Status, e.Code)
}

var errBodyTooLarge = errors.New("cdrclient: the response body is larger than 10 MiB")

type call struct {
	method string
	// target is the full URL. route is its path with a pattern in place of each identifier, for the telemetry.
	target, route string
	mutual        bool
	version       string
	bearer        string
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
		var oauth struct {
			Error string `json:"error"`
		}

		_ = json.Unmarshal(data, &oauth)

		return response{}, &ResponseError{Route: cl.route, Status: resp.StatusCode, Code: oauthCode(oauth.Error)}
	}

	return response{header: resp.Header, body: data}, nil
}

// oauthCode keeps only a value with the characters of an OAuth error code, so that the error text cannot carry other
// data of the response.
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
