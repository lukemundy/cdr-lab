package branddir

import (
	"net/http"
	"slices"
	"strings"

	"github.com/lukemundy/cdr-lab/pkg/platform/asset"
)

// SVGPolicy stops scripts and other resources when a browser opens an SVG file's URL directly. A page shows the file
// only in an img element, where a script cannot run.
const SVGPolicy = "default-src 'none'; style-src 'unsafe-inline'; sandbox"

type Routes interface {
	Handle(pattern string, handler http.Handler)
}

// Register adds the brand's logo, mark and styles. They contain no CDR data, so they need no authentication.
func (d Directory) Register(routes Routes) {
	d.RegisterImages(routes)
	routes.Handle("GET /brand/styles.css", asset.Handler("text/css; charset=utf-8", d.Styles(), ""))
}

// RegisterImages adds only the logo and the mark.
func (d Directory) RegisterImages(routes Routes) {
	routes.Handle("GET /brand/logo.svg", asset.Handler("image/svg+xml", d.logo, SVGPolicy))
	routes.Handle("GET /brand/mark.svg", asset.Handler("image/svg+xml", d.mark, SVGPolicy))
}

// Styles returns the stylesheet that sets the brand's colour scheme and each design system custom property with the
// brand's value.
func (d Directory) Styles() []byte {
	scheme := declaration{"color-scheme", "light"}
	// A bank's logo is legible on white (UI-0363), but not always on the surface of a dark brand.
	plate := declaration{"--ds-color-logo-plate", "transparent"}

	if d.Dark {
		scheme.value = "dark"
		plate.value = "#ffffff"
	}

	return stylesheet(append([]declaration{scheme, plate}, d.declarations...))
}

// StylesOf returns the stylesheet with only the given custom properties, for example "--ds-color-brand".
func (d Directory) StylesOf(properties []string) []byte {
	return stylesheet(slices.DeleteFunc(slices.Clone(d.declarations), func(dec declaration) bool {
		return !slices.Contains(properties, dec.property)
	}))
}

// stylesheet uses the selector :root:root, which has a higher specificity than the design system's :root. Thus the
// order of the stylesheets on a page has no effect.
func stylesheet(declarations []declaration) []byte {
	var css strings.Builder

	css.WriteString(":root:root {\n")

	for _, dec := range declarations {
		css.WriteString("  " + dec.property + ": " + dec.value + ";\n")
	}

	css.WriteString("}\n")

	return []byte(css.String())
}
