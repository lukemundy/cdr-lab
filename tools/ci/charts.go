package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

// umbrellaChart publishes in its own job, after the cluster job.
const umbrellaChart = "cdr-lab"

// jobResults is the needs context of a GitHub Actions job, keyed by job name.
type jobResults map[string]struct {
	Result  string            `json:"result"`
	Outputs map[string]string `json:"outputs"`
}

func writeCharts(stdout io.Writer, chartsDir fs.FS, args []string) error {
	flags := flag.NewFlagSet("charts", flag.ContinueOnError)
	chartChanged := flags.Bool("chart-changed", false, "the chart output of the changes job")
	needsJSON := flags.String("needs", "{}", "the needs context of the job as JSON, with the job of each service image")

	if err := flags.Parse(args); err != nil {
		return err
	}

	if flags.NArg() > 0 {
		return fmt.Errorf("charts takes no arguments, but got %q; give a bool flag as -chart-changed=false",
			flags.Args())
	}

	var needs jobResults
	if err := json.Unmarshal([]byte(*needsJSON), &needs); err != nil {
		return fmt.Errorf("read -needs: %w", err)
	}

	charts, err := serviceCharts(chartsDir)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(stdout, strings.Join(chartsToPublish(charts, *chartChanged, needs), " "))

	return err
}

// serviceCharts gives the chart directory names, which are the service directory names, in sorted order.
func serviceCharts(chartsDir fs.FS) ([]string, error) {
	files, err := fs.Glob(chartsDir, "*/Chart.yaml")
	if err != nil {
		return nil, err
	}

	var charts []string

	for _, file := range files {
		if chart := path.Dir(file); chart != umbrellaChart {
			charts = append(charts, chart)
		}
	}

	return charts, nil
}

func chartsToPublish(charts []string, chartChanged bool, needs jobResults) []string {
	var publish []string

	for _, chart := range charts {
		// The job of a service image calls service-image.yml, which gives the output published.
		if chartChanged || needs[chart+"-image"].Outputs["published"] == "true" {
			publish = append(publish, chart)
		}
	}

	return publish
}
