package app_test

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const svgLogoData = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 40"><rect width="120" height="40"/></svg>`

func pngLogo(t *testing.T) []byte {
	t.Helper()

	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, image.NewGray(image.Rect(0, 0, 4, 4))))

	return b.Bytes()
}

// Verifies: DR-0723
func TestALogoIsAnSVGOrAPNGOf256KiBOrLess(t *testing.T) {
	logo, err := app.NewLogo("image/svg+xml; charset=utf-8", []byte(svgLogoData))
	require.NoError(t, err)
	assert.Equal(t, app.Logo{MediaType: "image/svg+xml", Data: []byte(svgLogoData)}, logo)

	logo, err = app.NewLogo("image/png", pngLogo(t))
	require.NoError(t, err)
	assert.Equal(t, "image/png", logo.MediaType)

	padded := strings.Replace(
		svgLogoData,
		"<rect",
		"<rect class=\""+strings.Repeat("a", 256<<10-len(svgLogoData)-9)+"\"",
		1,
	)
	require.Len(t, padded, 256<<10)
	_, err = app.NewLogo("image/svg+xml", []byte(padded))
	require.NoError(t, err, "256 KiB")
}

// Verifies: DR-0723
func TestTheDataRecipientRefusesALogoThatIsNotAnSVGOrAPNGOf256KiBOrLess(t *testing.T) {
	tests := []struct {
		name      string
		mediaType string
		data      []byte
	}{
		{
			name: "more than 256 KiB", mediaType: "image/svg+xml",
			data: []byte(strings.Replace(svgLogoData, "<rect", "<rect class=\""+strings.Repeat("a", 256<<10)+"\"", 1)),
		},
		{name: "a JPEG", mediaType: "image/jpeg", data: []byte{0xff, 0xd8, 0xff}},
		{name: "an HTML page", mediaType: "text/html", data: []byte("<html></html>")},
		{name: "an SVG type with HTML", mediaType: "image/svg+xml", data: []byte("<html><script></script></html>")},
		{name: "a PNG type with an SVG", mediaType: "image/png", data: []byte(svgLogoData)},
		{name: "no media type", mediaType: "", data: []byte(svgLogoData)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := app.NewLogo(tc.mediaType, tc.data)

			require.ErrorIs(t, err, app.ErrLogoNotAccepted)
		})
	}
}
