package root

import (
	"bytes"
	"fmt"
	"regexp"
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
			assert.False(t, secretPattern(secret).MatchString(text), "%s contains %q", name, secret)
		}
	}

	return outcomes
}

// secretPattern matches a value with only digits as a whole word, because a time, a duration, a random hex ID or a
// group of a UUID can contain a short run of digits by chance. It matches each other value in any place.
func secretPattern(secret string) *regexp.Regexp {
	quoted := regexp.QuoteMeta(secret)
	if strings.Trim(secret, "0123456789") == "" {
		quoted = `(^|[^0-9a-z-])` + quoted + `([^0-9a-z-]|$)`
	}

	return regexp.MustCompile(`(?i)` + quoted)
}

func TestASecretOfDigitsMatchesOnlyAsAWholeWord(t *testing.T) {
	for text, want := range map[string]bool{
		`"postcode":"7469"`:                    true,
		"postcode 7469":                        true,
		"7469":                                 true,
		`"time":"2026-11-29T08:00:00.574690Z"`: false,
		"span 4f7469a0c1":                      false,
		"duration 17469":                       false,
		"x-fapi-interaction-id 1b4e28ba-2fa1-4d3b-7469-0242ac130003": false,
	} {
		assert.Equal(t, want, secretPattern("7469").MatchString(text), text)
	}

	assert.True(t, secretPattern("Potoroo.Bettong@Mail.test").MatchString("to potoroo.bettong@mail.test"))
}
