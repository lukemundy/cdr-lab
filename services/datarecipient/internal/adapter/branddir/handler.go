package branddir

import (
	"github.com/lukemundy/cdr-lab/pkg/platform/asset"
	shared "github.com/lukemundy/cdr-lab/pkg/platform/branddir"
)

// RegisterWebApp adds the brand's styles, logo, mark and photos.
func (b Brand) RegisterWebApp(routes shared.Routes) {
	b.Register(routes)

	for name, data := range b.photos {
		routes.Handle("GET /brand/"+name, asset.Handler("image/webp", data, ""))
	}
}
