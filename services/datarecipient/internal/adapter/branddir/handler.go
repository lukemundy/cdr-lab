package branddir

import (
	"github.com/lukemundy/cdr-lab/pkg/platform/asset"
	shared "github.com/lukemundy/cdr-lab/pkg/platform/branddir"
)

// RegisterWebApp adds the styles, the logo, the mark and the photos of the brand.
func (b Brand) RegisterWebApp(routes shared.Routes) {
	b.Register(routes)

	for name, data := range b.photos {
		routes.Handle("GET /brand/"+name, asset.Handler("image/webp", data, ""))
	}
}
