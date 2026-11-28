package webapp

import (
	"net/http"

	"github.com/lukemundy/cdr-lab/pkg/platform/asset"
	"github.com/lukemundy/cdr-lab/pkg/platform/branddir"
	"github.com/lukemundy/cdr-lab/pkg/platform/jsonhttp"
	"github.com/lukemundy/cdr-lab/pkg/platform/problem"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

const logoPathPrefix = "/bank-logos/"

type Banks interface {
	Banks() []app.SelectableBank
	// AccreditationNumber is the accreditation number of the data recipient on the Register.
	AccreditationNumber() string
	Logo(bankBrandID string) (app.Logo, bool)
}

type bankBody struct {
	BankBrandID string `json:"bankBrandId"`
	BrandName   string `json:"brandName"`
	LogoPath    string `json:"logoPath,omitempty"`
}

type banksBody struct {
	Banks               []bankBody `json:"banks"`
	AccreditationNumber string     `json:"accreditationNumber"`
}

func listBanks(banks Banks, details MemberDetails, s sessions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := memberWithDetails(w, r, s, details); !ok {
			return
		}

		body := banksBody{Banks: []bankBody{}, AccreditationNumber: banks.AccreditationNumber()}

		for _, bank := range banks.Banks() {
			b := bankBody{BankBrandID: bank.BrandID, BrandName: bank.Name}
			if bank.HasLogo {
				b.LogoPath = logoPathPrefix + bank.BrandID
			}

			body.Banks = append(body.Banks, b)
		}

		jsonhttp.Write(w, http.StatusOK, body)
	}
}

// A logo contains no data of a member, so it needs no session. The policy stops a script in an SVG when a browser
// opens the URL directly.
func bankLogo(banks Banks) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logo, ok := banks.Logo(r.PathValue("bankBrandId"))
		if !ok {
			problem.Write(w, http.StatusNotFound, "The bank has no logo.")
			return
		}

		asset.Handler(logo.MediaType, logo.Data, branddir.SVGPolicy).ServeHTTP(w, r)
	}
}

func memberWithDetails(w http.ResponseWriter, r *http.Request, s sessions, details MemberDetails) (int64, bool) {
	memberID, ok := s.SubjectOf(r)
	if !ok {
		s.refuse(w, r)
		return 0, false
	}

	_, found, err := details.Read(r.Context(), memberID)

	switch {
	case err != nil:
		failed(r, err)
		problem.WriteUnexpected(w, r, err, "We could not get your details. Try again in a few minutes.")

		return 0, false
	case !found:
		problem.Write(w, http.StatusForbidden, "Give your details before you connect a bank.")

		return 0, false
	}

	return memberID, true
}
