// Package publicapi serves the public listener of the data recipient: the JWKS, the sector identifier document and
// the CDR Arrangement Revocation endpoint.
package publicapi

import (
	"net/http"

	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
)

type Ports struct {
	JWKS        func() any
	RedirectURI string
	NoticeJWTs  NoticeJWTs
	Notices     Notices
}

func Register(mux *http.ServeMux, ports Ports) {
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, _ *http.Request) {
		// Each data holder gets the keys again at each use, for example after a key rotation.
		w.Header().Set("Cache-Control", "no-cache")
		jsonhttp.Write(w, http.StatusOK, ports.JWKS())
	})
	mux.HandleFunc("GET /sector-identifier.json", func(w http.ResponseWriter, _ *http.Request) {
		jsonhttp.Write(w, http.StatusOK, []string{ports.RedirectURI})
	})
	mux.HandleFunc(RevocationPath, revocation(ports.NoticeJWTs, ports.Notices))
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
}
