package branddir_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/branddir"
)

func TestCheckSVGNeedsOneSVGRootElementInTheSVGNamespace(t *testing.T) {
	require.NoError(t, branddir.CheckSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)))

	for name, data := range map[string]string{
		"no SVG namespace":      `<svg/>`,
		"an HTML root":          `<html xmlns="http://www.w3.org/2000/svg"></html>`,
		"two root elements":     `<svg xmlns="http://www.w3.org/2000/svg"/><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"XML that is not valid": `<svg xmlns="http://www.w3.org/2000/svg">`,
		"no root element":       ``,
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, branddir.CheckSVG([]byte(data)))
		})
	}
}
