package main

import (
	"bytes"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testCharts = fstest.MapFS{
	"cdr-lab/Chart.yaml":       {},
	"dataholder/Chart.yaml":    {},
	"datarecipient/Chart.yaml": {},
	"register/Chart.yaml":      {},
	"internal/charttest/a.go":  {},
}

func TestServiceChartsAreTheChartsExceptTheUmbrellaChart(t *testing.T) {
	charts, err := serviceCharts(testCharts)
	require.NoError(t, err)

	assert.Equal(t, []string{"dataholder", "datarecipient", "register"}, charts)
}

func TestChartChangePublishesEachServiceChart(t *testing.T) {
	needs := jobResults{"register-image": {Outputs: map[string]string{"published": "false"}}}

	got := chartsToPublish([]string{"dataholder", "datarecipient", "register"}, true, needs)

	assert.Equal(t, []string{"dataholder", "datarecipient", "register"}, got)
}

func TestPublishedImagePublishesItsChart(t *testing.T) {
	needs := jobResults{
		"register-image":      {Outputs: map[string]string{"published": "true"}},
		"dataholder-image":    {Outputs: map[string]string{"published": "false"}},
		"datarecipient-image": {Outputs: map[string]string{"published": "true"}},
	}

	got := chartsToPublish([]string{"dataholder", "datarecipient", "register"}, false, needs)

	assert.Equal(t, []string{"datarecipient", "register"}, got)
}

func TestNoChartChangeAndNoPublishedImagePublishesNoChart(t *testing.T) {
	needs := jobResults{"register-image": {Outputs: map[string]string{}}}

	got := chartsToPublish([]string{"dataholder", "datarecipient", "register"}, false, needs)

	assert.Empty(t, got)
}

func TestChartsCommandPrintsTheChartsOnOneLine(t *testing.T) {
	var out bytes.Buffer

	err := writeCharts(&out, testCharts, []string{
		"-chart-changed=false",
		"-needs", `{"register-image":{"result":"success","outputs":{"published":"true"}},` +
			`"dataholder-image":{"result":"success","outputs":{"published":"true"}},` +
			`"datarecipient-image":{"result":"success","outputs":{"published":"false"}}}`,
	})
	require.NoError(t, err)

	assert.Equal(t, "dataholder register\n", out.String())
}

func TestChartsCommandRefusesNeedsThatAreNotJSON(t *testing.T) {
	err := writeCharts(&bytes.Buffer{}, testCharts, []string{"-chart-changed=false", "-needs", "register"})

	require.ErrorContains(t, err, "-needs")
}

// A bool flag takes its value only with "=", so "-chart-changed false" would read false as an argument.
func TestChartsCommandRefusesArguments(t *testing.T) {
	err := writeCharts(&bytes.Buffer{}, testCharts, []string{"-chart-changed", "false"})

	require.ErrorContains(t, err, "-chart-changed=false")
}
