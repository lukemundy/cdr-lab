package main

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

var testImages = map[string][]string{
	"register":      {"services/register", "pkg", ":(exclude)*.md", ":(exclude)docs"},
	"dataholder":    {"services/dataholder", "pkg", ":(exclude)*.md", ":(exclude)docs"},
	"datarecipient": {"services/datarecipient", "pkg", ":(exclude)*.md", ":(exclude)docs"},
	"cdrlab":        {"cli/cdrlab", "pkg", ":(exclude)*.md", ":(exclude)docs"},
}

type history struct {
	t    *testing.T
	repo gitRepo
}

// newHistory makes a repository with a first commit that has one file in each input of the change detection.
func newHistory(t *testing.T) (history, string) {
	t.Helper()

	h := history{t: t, repo: gitRepo{dir: t.TempDir()}}
	h.git("init", "--quiet", "--initial-branch=main")

	first := h.change("first", "README.md", "docs/a.md", "mise.toml", "services/register/a.go", "pkg/a.go",
		"web/a.ts", "charts/register/Chart.yaml", "tools/speccheck/a.go", ".github/workflows/ci.yml")

	return h, first
}

func (h history) git(args ...string) string {
	h.t.Helper()

	//nolint:gosec // The arguments are the git commands of the tests.
	cmd := exec.CommandContext(h.t.Context(), "git",
		append([]string{"-C", h.repo.dir, "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")

	out, err := cmd.CombinedOutput()
	require.NoError(h.t, err, string(out))

	return strings.TrimSpace(string(out))
}

// change writes new content to each path, commits the paths and returns the full commit ID.
func (h history) change(message string, paths ...string) string {
	h.t.Helper()

	for _, path := range paths {
		file := filepath.Join(h.repo.dir, path)
		require.NoError(h.t, os.MkdirAll(filepath.Dir(file), 0o750))
		require.NoError(h.t, os.WriteFile(file, []byte(message+path), 0o600))
	}

	h.git("add", "--all")
	h.git("commit", "--quiet", "--message", message)

	return h.git("rev-parse", "HEAD")
}

// want gives the output lines of the change detection, with true for each named output and false for the others.
func want(trueOutputs ...string) string {
	var b strings.Builder

	for _, name := range outputNames {
		fmt.Fprintf(&b, "%s=%t\n", name, slices.Contains(trueOutputs, name))
	}

	return b.String()
}

func detect(t *testing.T, h history, req changeRequest) string {
	t.Helper()

	outputs, err := detectChanges(t.Context(), h.repo, req, testImages)
	require.NoError(t, err)

	return formatOutputs(outputs)
}

func TestOutputNamesAreTheOutputsOfTheChangesJob(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	require.NoError(t, err)

	var workflow struct {
		Jobs map[string]struct {
			Outputs map[string]string `yaml:"outputs"`
		} `yaml:"jobs"`
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))

	assert.ElementsMatch(t, slices.Collect(maps.Keys(workflow.Jobs["changes"].Outputs)), outputNames)
}

func TestPullRequestComparesWithTheFirstParent(t *testing.T) {
	h, _ := newHistory(t)
	h.change("service", "services/register/b.go")

	got := detect(t, h, changeRequest{event: "pull_request"})

	assert.Equal(t, want("go", "conformance", "register-image", "cluster", "spec"), got)
}

func TestPushComparesWithTheCommitBefore(t *testing.T) {
	h, first := newHistory(t)
	h.change("web", "web/b.ts")
	h.change("chart", "charts/register/values.yaml")

	got := detect(t, h, changeRequest{event: "push", before: first})

	assert.Equal(t, want("web", "chart", "cluster", "spec"), got)
}

func TestPushWithNoBaseCommitRunsAllJobs(t *testing.T) {
	for name, before := range map[string]string{
		"zero commit ID":       strings.Repeat("0", 40),
		"commit not in clone":  strings.Repeat("a", 40),
		"no before":            "",
		"not a commit ID form": "--output=x",
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := newHistory(t)
			h.change("pkg", "pkg/b.go")

			got := detect(t, h, changeRequest{event: "push", before: before})

			assert.Equal(t, want(outputNames...), got)
		})
	}
}

func TestWorkflowDispatchRunsAllJobs(t *testing.T) {
	h, _ := newHistory(t)
	h.change("docs", "README.md")

	got := detect(t, h, changeRequest{event: "workflow_dispatch"})

	assert.Equal(t, want(outputNames...), got)
}

func TestScheduleRunsOnlyTheAudit(t *testing.T) {
	h, _ := newHistory(t)
	h.change("service", "services/register/b.go")

	got := detect(t, h, changeRequest{event: "schedule", base: "HEAD^1"})

	assert.Equal(t, want("audit"), got)
}

func TestMarkdownChangeRunsOnlyTheSpecificationCheck(t *testing.T) {
	h, _ := newHistory(t)
	h.change("docs", "README.md", "docs/a.md", "services/register/design/README.md", "charts/register/README.md")

	got := detect(t, h, changeRequest{event: "pull_request"})

	assert.Equal(t, want("spec"), got)
}

func TestChangeInDocsThatIsNotMarkdownRunsNoJob(t *testing.T) {
	h, _ := newHistory(t)
	h.change("docs", "docs/diagram.svg")

	got := detect(t, h, changeRequest{event: "pull_request"})

	assert.Equal(t, want(), got)
}

// The test fixtures of tools/ are Markdown, so a Markdown change in tools/ runs the Go tests.
func TestMarkdownChangeInToolsRunsTheGoTests(t *testing.T) {
	h, _ := newHistory(t)
	h.change("fixture", "tools/speccheck/testdata/a.md")

	got := detect(t, h, changeRequest{event: "pull_request"})

	assert.Equal(t, want("go", "spec"), got)
}

// A change to the change detection or to a composite action, as to ci.yml, runs each job that the shared inputs start.
func TestChangeToASharedInputRunsTheSharedJobs(t *testing.T) {
	sharedJobs := []string{"go", "conformance", "web", "audit", "chart", "cluster", "spec"}
	tests := []struct {
		path string
		want string
	}{
		{path: "tools/ci/changes.go", want: want(sharedJobs...)},
		{path: ".github/workflows/ci.yml", want: want(append(sharedJobs, "workflows")...)},
		{path: "mise.toml", want: want(append(sharedJobs, "workflows")...)},
		{path: ".github/workflows/service-image.yml", want: want(append(sharedJobs, "workflows")...)},
		{path: ".github/actions/install-mise/action.yml", want: want(append(sharedJobs, "workflows")...)},
	}

	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			h, _ := newHistory(t)
			h.change("shared", tc.path)

			got := detect(t, h, changeRequest{event: "pull_request"})

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestImageInputChangeRunsTheClusterJob(t *testing.T) {
	h, _ := newHistory(t)
	h.change("cli", "cli/cdrlab/a.go")

	got := detect(t, h, changeRequest{event: "pull_request"})

	assert.Equal(t, want("go", "conformance", "cdrlab-image", "cluster", "spec"), got)
}

func TestImageInputOutsideTheBackendRunsTheClusterJob(t *testing.T) {
	h, _ := newHistory(t)
	images := map[string][]string{
		"register": {"web"}, "dataholder": {"web"}, "datarecipient": {"web"}, "cdrlab": {"cli/cdrlab"},
	}

	h.change("web", "web/b.ts")

	outputs, err := detectChanges(t.Context(), h.repo, changeRequest{event: "pull_request"}, images)
	require.NoError(t, err)

	assert.Equal(t, want("web", "register-image", "dataholder-image", "datarecipient-image", "cluster", "spec"),
		formatOutputs(outputs))
}

func TestBaseComparesWithTheGivenCommit(t *testing.T) {
	h, first := newHistory(t)
	h.change("workflow", ".github/zizmor.yml")
	h.change("docs", "README.md")

	got := detect(t, h, changeRequest{base: first})

	assert.Equal(t, want("workflows", "spec"), got)
}

func TestNoEventAndNoBaseRunsAllJobs(t *testing.T) {
	h, _ := newHistory(t)
	h.change("docs", "README.md")

	got := detect(t, h, changeRequest{})

	assert.Equal(t, want(outputNames...), got)
}

func TestImageWithNoInputsIsAnError(t *testing.T) {
	h, _ := newHistory(t)
	h.change("docs", "README.md")

	_, err := detectChanges(t.Context(), h.repo, changeRequest{event: "pull_request"},
		map[string][]string{"register": {"pkg"}})

	require.ErrorContains(t, err, "dataholder")
}
