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

var ErrLogoNotAccepted = errors.New("logo is not an SVG or PNG of 256 KiB or less")

// Logo is a copy of a bank's logo.
type Logo struct {
	MediaType string
	Data      []byte
}

// NewLogo checks the data against the media type, because the bank supplies the media type and the data recipient
// serves the copy with it.
func NewLogo(contentType string, data []byte) (Logo, error) {
	if len(data) > MaxLogoBytes {
		return Logo{}, fmt.Errorf("%w: %d bytes", ErrLogoNotAccepted, len(data))
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return Logo{}, fmt.Errorf("%w: media type not valid", ErrLogoNotAccepted)
	}

	switch mediaType {
	case mediaTypeSVG:
		err = branddir.CheckSVG(data)
	case mediaTypePNG:
		_, err = png.DecodeConfig(bytes.NewReader(data))
	default:
		return Logo{}, fmt.Errorf("%w: media type %s", ErrLogoNotAccepted, mediaType)
	}

	if err != nil {
		return Logo{}, fmt.Errorf("%w: %w", ErrLogoNotAccepted, err)
	}

	return Logo{MediaType: mediaType, Data: data}, nil
}
