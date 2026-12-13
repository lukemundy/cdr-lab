package main

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// outputNames are the outputs of the changes job of ci.yml, in the order of its log.
var outputNames = []string{
	"go", "conformance", "web", "register-image", "dataholder-image", "datarecipient-image", "cdrlab-image",
	"audit", "chart", "cluster", "spec", "workflows",
}

// imageNames are the keys of .github/image-inputs.json.
var imageNames = []string{"register", "dataholder", "datarecipient", "cdrlab"}

// tools/ci decides which jobs run, so a change to it runs each job, as a change to ci.yml does. The jobs also use the
// reusable workflow and the composite actions.
var shared = []string{
	"mise.toml", ".github/workflows/ci.yml", ".github/workflows/service-image.yml", ".github/actions", "tools/ci",
}

var backend = []string{
	"go.mod", "go.sum", "composeproject.go", "lab", "pkg", "cli", "services", "conformance", "compose.yaml",
}

var docsExcluded = []string{":(exclude)*.md", ":(exclude)docs"}

type changeRequest struct {
	// event is the GitHub event name. Empty for a local run.
	event  string
	before string
	// base overrides the base commit that the event gives.
	base string
}

type output struct {
	name    string
	changed bool
}

// detectChanges gives the value of each output of the changes job. An output is true when one of its inputs changed
// from the base commit to HEAD, when there is no base commit, or when git diff fails.
func detectChanges(ctx context.Context, repo gitRepo, req changeRequest, images map[string][]string) ([]output,
	error,
) {
	for _, image := range imageNames {
		if len(images[image]) == 0 {
			return nil, fmt.Errorf("the image inputs have no pathspecs for %s", image)
		}
	}

	if req.event == "schedule" {
		return outputsOf(map[string]bool{"audit": true}), nil
	}

	base := baseCommit(ctx, repo, req)
	changedAll := func(pathspecs ...[]string) bool {
		return base == "" || repo.changedSince(ctx, base, slices.Concat(pathspecs...))
	}
	// A change to Markdown or to docs/ does not count.
	changed := func(pathspecs ...[]string) bool {
		return changedAll(append(pathspecs, docsExcluded)...)
	}

	values := map[string]bool{}
	// Go tests check the brand directory contract against the token names and the fonts of the design system. The test
	// fixtures of tools/ are Markdown, so each change in tools/ counts.
	values["go"] = changed(shared, backend, []string{
		".golangci.yml", "web/packages/tokens/tokens",
		"web/packages/tokens/fonts.json",
	}) || changedAll([]string{"tools"})
	values["conformance"] = changed(shared, backend, []string{".dockerignore"})
	values["web"] = changed(shared, []string{
		"web", "services/register/internal/adapter/console/openapi.yaml",
		"services/dataholder/internal/adapter/console/openapi.yaml",
		"services/dataholder/internal/adapter/banksite/openapi.yaml", "services/dataholder/brands",
		"services/dataholder/internal/adapter/consumerpages/testdata", "services/datarecipient/brands",
		"services/datarecipient/internal/adapter/webapp/openapi.yaml",
		"services/datarecipient/internal/adapter/branddir/testdata",
	})

	// The cluster job runs when an input of an image, a chart or the conformance suite changes.
	cluster := values["conformance"]

	// The image inputs give their own excludes.
	for _, image := range imageNames {
		values[image+"-image"] = changedAll(images[image])
		cluster = cluster || values[image+"-image"]
	}

	values["audit"] = changed(shared, []string{"osv-scanner.toml", "go.mod", "go.sum", "web/pnpm-lock.yaml"})
	values["chart"] = changed(shared, []string{"charts", "go.mod", "go.sum"})
	values["cluster"] = cluster || values["chart"]
	// The specifications, the Go imports that their library tables list, and the tests' Verifies comments.
	values["spec"] = changedAll(shared, []string{"tools/speccheck", "*.md", "*.go", "*.ts", "*.tsx"})
	// mise.toml pins the workflow linters.
	values["workflows"] = changedAll([]string{"mise.toml", ".github"})

	return outputsOf(values), nil
}

// baseCommit is empty when the run has no base commit. A push from a new branch, or with a commit that the clone does
// not have, has none.
func baseCommit(ctx context.Context, repo gitRepo, req changeRequest) string {
	if req.base != "" {
		return req.base
	}

	switch req.event {
	case "pull_request":
		// The base is the first parent of the pull request's merge commit.
		return "HEAD^1"
	case "push":
		if repo.isCommit(ctx, req.before) {
			return req.before
		}
	}

	return ""
}

func outputsOf(values map[string]bool) []output {
	outputs := make([]output, 0, len(outputNames))
	for _, name := range outputNames {
		outputs = append(outputs, output{name: name, changed: values[name]})
	}

	return outputs
}

// formatOutputs gives the lines of $GITHUB_OUTPUT.
func formatOutputs(outputs []output) string {
	var b strings.Builder
	for _, o := range outputs {
		fmt.Fprintf(&b, "%s=%t\n", o.name, o.changed)
	}

	return b.String()
}

type gitRepo struct {
	dir string
}

func (g gitRepo) isCommit(ctx context.Context, rev string) bool {
	if rev == "" || strings.HasPrefix(rev, "-") {
		return false
	}

	//nolint:gosec // The revision does not start with "-", so git cannot read it as a flag.
	return exec.CommandContext(ctx, "git", "-C", g.dir, "cat-file", "-e", rev+"^{commit}").Run() == nil
}

// changedSince is also true when git diff fails.
func (g gitRepo) changedSince(ctx context.Context, base string, pathspecs []string) bool {
	args := append([]string{"-C", g.dir, "diff", "--quiet", "--end-of-options", base, "HEAD", "--"}, pathspecs...)

	//nolint:gosec // The base is after --end-of-options and the pathspecs after "--", so git reads no flag from them.
	return exec.CommandContext(ctx, "git", args...).Run() != nil
}
