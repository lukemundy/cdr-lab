package root

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// assertNoSecretInTelemetry compares with no difference for upper and lower case. It gives the number of spans with
// each app.outcome.
func assertNoSecretInTelemetry(
	t *testing.T, spans *tracetest.SpanRecorder, metrics *sdkmetric.ManualReader, logs *bytes.Buffer, secrets []string,
) map[string]int {
	t.Helper()

	var spanTexts []string

	outcomes := map[string]int{}

	for _, span := range spans.Ended() {
		parts := []string{span.Name(), span.Status().Description}
		for _, a := range span.Attributes() {
			parts = append(parts, a.Value.String())
			if a.Key == "app.outcome" {
				outcomes[a.Value.AsString()]++
			}
		}

		for _, e := range span.Events() {
			parts = append(parts, e.Name)
			for _, a := range e.Attributes {
				parts = append(parts, a.Value.String())
			}
		}

		spanTexts = append(spanTexts, strings.Join(parts, "\n"))
	}

	var rm metricdata.ResourceMetrics
	require.NoError(t, metrics.Collect(t.Context(), &rm))

	for name, text := range map[string]string{
		"spans": strings.Join(spanTexts, "\n"), "metrics": fmt.Sprintf("%+v", rm), "logs": logs.String(),
	} {
		for _, secret := range secrets {
			assert.NotContains(t, strings.ToLower(text), strings.ToLower(secret), name)
		}
	}

	return outcomes
}
