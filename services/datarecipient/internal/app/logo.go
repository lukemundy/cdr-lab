package app

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"mime"

	"github.com/lukemundy/cdr-lab/pkg/platform/branddir"
)

const (
	MaxLogoBytes = 256 << 10

	mediaTypeSVG = "image/svg+xml"
	mediaTypePNG = "image/png"
)

var ErrLogoNotAccepted = errors.New("the logo is not an SVG or a PNG of 256 KiB or less")

// Logo is a copy of the logo of a bank.
type Logo struct {
	MediaType string
	Data      []byte
}

// NewLogo checks the data against the media type, because the bank gives the media type and the data recipient
// serves the copy with it.
func NewLogo(contentType string, data []byte) (Logo, error) {
	if len(data) > MaxLogoBytes {
		return Logo{}, fmt.Errorf("%w: it has %d bytes", ErrLogoNotAccepted, len(data))
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return Logo{}, fmt.Errorf("%w: the media type is not valid", ErrLogoNotAccepted)
	}

	switch mediaType {
	case mediaTypeSVG:
		err = branddir.CheckSVG(data)
	case mediaTypePNG:
		_, err = png.DecodeConfig(bytes.NewReader(data))
	default:
		return Logo{}, fmt.Errorf("%w: the media type is %s", ErrLogoNotAccepted, mediaType)
	}

	if err != nil {
		return Logo{}, fmt.Errorf("%w: %w", ErrLogoNotAccepted, err)
	}

	return Logo{MediaType: mediaType, Data: data}, nil
}
