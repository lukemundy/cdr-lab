// Package branddir reads a data holder's brand directory, and serves the brand to the pages, the online bank
// site and the operator console. The shared files and rules are in pkg/platform/branddir. This package adds the
// data holder's files and rules.
package branddir

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	shared "github.com/lukemundy/cdr-lab/pkg/platform/branddir"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/domain"
)

const productsFile = "products.json"

type Brand struct {
	shared.Directory

	BSB    string
	Layout string
	// Products holds each product of the catalogue as JSON text.
	Products [][]byte

	photos map[string][]byte
}

func (b Brand) Photos() []string {
	return slices.Sorted(maps.Keys(b.photos))
}

// ProductCheck returns an error that names each product and rule that fails.
type ProductCheck func(products [][]byte) error

type brandJSON struct {
	shared.BrandFields

	BSB    string `json:"bsb"`
	Layout string `json:"layout"`
}

// Load validates each file in the root of dir, and returns one error that names each file and rule that
// fails.
func Load(dir fs.FS, checkProducts ProductCheck) (Brand, error) {
	var (
		fields     brandJSON
		brandValid bool
		b          Brand
	)

	spec := shared.Spec{
		BrandFile: &fields,
		CheckBrandFile: func() error {
			if err := checkBrandFields(fields); err != nil {
				return err
			}

			brandValid = true

			return nil
		},
		Files:    map[string]shared.Limit{productsFile: shared.JSONLimit},
		Optional: photoLimit,
		Check: func(d shared.Directory) []error {
			// A hero photo skips the aspect ratio check when the brand file is not valid.
			layout := ""
			if brandValid {
				layout = fields.Layout
			}

			var errs []error

			b.photos = map[string][]byte{}

			for _, name := range slices.Sorted(maps.Keys(d.Files)) {
				if _, isPhoto := photoLimit(name); isPhoto {
					errs = appendError(errs, shared.FileError(name, checkPhoto(name, d.Files[name], layout)))
					b.photos[name] = d.Files[name]
				}
			}

			if data, found := d.Files[productsFile]; found {
				products, err := ReadProducts(bytes.NewReader(data))
				if err == nil {
					err = checkProducts(products)
				}

				errs = appendError(errs, shared.FileError(productsFile, err))
				b.Products = products
			}

			return errs
		},
	}

	d, err := shared.Load(dir, spec)
	if err != nil {
		return Brand{}, err
	}

	b.Directory = d
	b.BSB, b.Layout = fields.BSB, fields.Layout

	return b, nil
}

func appendError(errs []error, err error) []error {
	if err == nil {
		return errs
	}

	return append(errs, err)
}

func checkBrandFields(b brandJSON) error {
	if !domain.ValidBSB(b.BSB) {
		return errors.New("bsb: must be 6 digits")
	}

	if !slices.Contains(layoutNames, b.Layout) {
		quoted := make([]string, len(layoutNames))
		for i, name := range layoutNames {
			quoted[i] = strconv.Quote(name)
		}

		return errors.New("layout: must be one of " + strings.Join(quoted, ", "))
	}

	return nil
}
