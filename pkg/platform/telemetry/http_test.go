package telemetry

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	route  = "/accounts/{accountId}"
	secret = "secret-account-id"
)

func serve(t *testing.T, target string) (tracetest.SpanStub, metricdata.ResourceMetrics) {
	t.Helper()

	spans := tracetest.NewInMemoryExporter()
	tp := NewTracerProvider(sdktrace.WithSyncer(spans))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+route, func(http.ResponseWriter, *http.Request) {})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	req.Host = "attacker-controlled.example"
	newHTTPHandler(mux, tp, mp).ServeHTTP(httptest.NewRecorder(), req)

	got := spans.GetSpans()
	require.Len(t, got, 1)

	var rm metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &rm))

	return got[0], rm
}

func attrs(span tracetest.SpanStub) map[string]string {
	m := make(map[string]string, len(span.Attributes))
	for _, a := range span.Attributes {
		m[string(a.Key)] = a.Value.String()
	}

	return m
}

func assertNoSecret(t *testing.T, span tracetest.SpanStub) {
	t.Helper()

	for key, value := range attrs(span) {
		assert.NotContains(t, value, secret, "attribute %s contains the raw URL", key)
	}

	if query, found := attrs(span)[string(semconv.URLQueryKey)]; found {
		assert.Equal(t, redacted, query)
	}
}

// Verifies: TELE-0005, TELE-0007
func TestHTTPHandlerRecordsRouteNotRawPath(t *testing.T) {
	span, _ := serve(t, "/accounts/"+secret+"?page="+secret)

	assert.Equal(t, "GET "+route, span.Name)
	assert.Equal(t, route, attrs(span)[string(semconv.HTTPRouteKey)])
	assert.Equal(t, route, attrs(span)[string(semconv.URLPathKey)])
	assert.Equal(t, redacted, attrs(span)[string(semconv.URLQueryKey)], "otelhttp records the query string")
	assertNoSecret(t, span)
}

// Verifies: TELE-0006
func TestHTTPHandlerRedactsPathWithNoRoute(t *testing.T) {
	span, _ := serve(t, "/unknown/"+secret)

	assert.Equal(t, "GET", span.Name)
	assert.Equal(t, redacted, attrs(span)[string(semconv.URLPathKey)])
	assertNoSecret(t, span)
}

// The test gives the span the attribute itself, so that the result does not change with the version of otelhttp.
// Verifies: TELE-0007
func TestTheRedactorReplacesTheQueryString(t *testing.T) {
	spans := tracetest.NewInMemoryExporter()
	tp := NewTracerProvider(sdktrace.WithSyncer(spans))

	_, span := tp.Tracer("test").Start(t.Context(), "GET", trace.WithAttributes(semconv.URLQuery("q="+secret)))
	span.End()

	got := spans.GetSpans()
	require.Len(t, got, 1)
	assert.Equal(t, redacted, attrs(got[0])[string(semconv.URLQueryKey)])
}

// Verifies: TELE-0010
func TestHTTPHandlerRecordsOnlyTheActiveRequestsWithNoAttributes(t *testing.T) {
	_, rm := serve(t, "/accounts/"+secret)

	require.Len(t, rm.ScopeMetrics, 1)
	require.Len(t, rm.ScopeMetrics[0].Metrics, 1)

	m := rm.ScopeMetrics[0].Metrics[0]
	assert.Equal(t, "http.server.active_requests", m.Name)

	points := m.Data.(metricdata.Sum[int64]).DataPoints
	require.Len(t, points, 1)
	assert.Equal(t, 0, points[0].Attributes.Len())
	assert.Equal(t, int64(0), points[0].Value, "no request is active after the response")
}

// Verifies: TELE-0010
func TestHTTPHandlerCountsARequestWhileItIsActive(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))

	var active int64

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+route, func(_ http.ResponseWriter, r *http.Request) {
		var rm metricdata.ResourceMetrics
		assert.NoError(t, reader.Collect(r.Context(), &rm))
		active = rm.ScopeMetrics[0].Metrics[0].Data.(metricdata.Sum[int64]).DataPoints[0].Value
	})

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/accounts/1", nil)
	newHTTPHandler(mux, sdktrace.NewTracerProvider(), mp).ServeHTTP(httptest.NewRecorder(), req)

	assert.Equal(t, int64(1), active)
}
