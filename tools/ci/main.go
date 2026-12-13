// Command ci holds the logic of the steps of the CI workflow, so that a contributor can run each step locally and the
// logic has tests. Run it from the root of the repository.
//
//	go run ./tools/ci changes -base "$(git merge-base origin/main HEAD)"
//	go run ./tools/ci changes -event push -before <commit>
//	go run ./tools/ci charts -chart-changed=false -needs '{"register-image":{"outputs":{"published":"true"}}}'
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usage = "usage: ci changes|charts [flags]; ci <command> -h gives the flags"

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ci: %v\n", err)

		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}

	switch args[0] {
	case "changes":
		return runChanges(ctx, args[1:], stdout)
	case "charts":
		return writeCharts(stdout, os.DirFS("charts"), args[1:])
	default:
		return errors.New(usage)
	}
}

func runChanges(ctx context.Context, args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("changes", flag.ContinueOnError)
	event := flags.String("event", "", "the GitHub event name; empty for a local run")
	before := flags.String("before", "", "the commit before a push")
	base := flags.String("base", "", "the base commit; it overrides the base of the event")
	inputsFile := flags.String("inputs", ".github/image-inputs.json", "the file of the image inputs of each image")

	if err := flags.Parse(args); err != nil {
		return err
	}

	images, err := readInputs(*inputsFile)
	if err != nil {
		return err
	}

	outputs, err := detectChanges(ctx, gitRepo{dir: "."}, changeRequest{event: *event, before: *before, base: *base},
		images)
	if err != nil {
		return err
	}

	_, err = io.WriteString(stdout, formatOutputs(outputs))

	return err
}

// readInputs is keyed by image name.
func readInputs(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // The path is a flag of a repository tool.
	if err != nil {
		return nil, fmt.Errorf("read image inputs: %w", err)
	}

	var inputs map[string][]string
	if err := json.Unmarshal(data, &inputs); err != nil {
		return nil, fmt.Errorf("read image inputs %s: %w", path, err)
	}

	return inputs, nil
}
