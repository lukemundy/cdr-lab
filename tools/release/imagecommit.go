package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// readInputs reads each service's image-input git pathspecs, by service directory name.
func readInputs(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // The path is a flag of a repository tool that a maintainer runs.
	if err != nil {
		return nil, fmt.Errorf("read image inputs: %w", err)
	}

	var inputs map[string][]string
	if err := json.Unmarshal(data, &inputs); err != nil {
		return nil, fmt.Errorf("read image inputs %s: %w", path, err)
	}

	return inputs, nil
}

// imageCommit walks the first-parent history back from rev, and returns the first commit that has a published image. It
// refuses when a commit after the image commit changes an image input, because that commit's image is not published.
func imageCommit(ctx context.Context, repo gitRepo, published func(commit string) (bool, error), rev string,
	pathspecs []string,
) (string, error) {
	lastChange, err := repo.run(ctx, append([]string{"log", "-1", "--first-parent", "--format=%H", rev, "--"},
		pathspecs...)...)
	if err != nil {
		return "", err
	}

	if len(lastChange) == 0 {
		return "", fmt.Errorf("no commit at or before %s changes an image input", rev)
	}

	commits, err := repo.run(ctx, "rev-list", "--first-parent", rev, "--")
	if err != nil {
		return "", err
	}

	for _, commit := range commits {
		ok, err := published(commit)
		if err != nil {
			return "", err
		}

		if ok {
			return commit, nil
		}

		if commit == lastChange[0] {
			break
		}
	}

	return "", fmt.Errorf("commit %s changes an image input, and no image is published at or after it",
		lastChange[0])
}
