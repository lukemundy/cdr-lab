package webapp_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>`

type fakeBanks struct {
	banks []app.SelectableBank
	logos map[string]app.Logo
}

func (f fakeBanks) Banks() []app.SelectableBank { return f.banks }

func (fakeBanks) AccreditationNumber() string { return "ADR-SRL-0001" }

func (f fakeBanks) Logo(bankBrandID string) (app.Logo, bool) {
	logo, ok := f.logos[bankBrandID]

	return logo, ok
}

var banks = fakeBanks{
	banks: []app.SelectableBank{
		{BrandID: "6a1c4f2e-harbour", Name: "Harbour Bank"},
		{BrandID: "d7385786-wattle", Name: "Wattle Bank", HasLogo: true},
	},
	logos: map[string]app.Logo{"d7385786-wattle": {MediaType: "image/svg+xml", Data: []byte(logoSVG)}},
}

func banksSite(t *testing.T, details *fakeMemberDetails) (site, *http.Cookie) {
	t.Helper()

	s, cookie := detailsSite(t, details)
	s.ports.Banks = banks

	return s, cookie
}

func withDetails() *fakeMemberDetails {
	return &fakeMemberDetails{details: map[int64]domain.MemberDetails{memberID: {
		GivenNames: "Alex", DateOfBirth: time.Date(1990, time.March, 15, 0, 0, 0, 0, time.UTC),
	}}}
}

// Verifies: DR-0801, DR-0722, DR-0804
func TestTheBankListGivesEachBankWithTheLogoOnTheOriginOfTheWebApp(t *testing.T) {
	s, cookie := banksSite(t, withDetails())

	r := s.do(t, http.MethodGet, "/api/banks", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"banks": [
		{"bankBrandId": "6a1c4f2e-harbour", "brandName": "Harbour Bank"},
		{"bankBrandId": "d7385786-wattle", "brandName": "Wattle Bank", "logoPath": "/bank-logos/d7385786-wattle"}
	], "accreditationNumber": "ADR-SRL-0001"}`, r.rec.Body.String())
}

// Verifies: DR-0803
func TestTheBankListNeedsASessionAndTheMemberDetails(t *testing.T) {
	s, cookie := banksSite(t, &fakeMemberDetails{details: map[int64]domain.MemberDetails{}})

	assert.Equal(t, http.StatusForbidden, s.do(t, http.MethodGet, "/api/banks", "").rec.Code, "no session")

	r := s.do(t, http.MethodGet, "/api/banks", "", cookie)
	assert.Equal(t, http.StatusForbidden, r.rec.Code, "no member details")
	assert.Contains(t, r.rec.Body.String(), "Enter your details")
}

// Verifies: DR-0722, DR-0724
func TestTheWebAppServesTheCopyOfALogoInASandbox(t *testing.T) {
	s, _ := banksSite(t, withDetails())

	rec := serve(t, s.ports, http.MethodGet, "/bank-logos/d7385786-wattle")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, logoSVG, rec.Body.String())
	assert.Equal(t, "image/svg+xml", rec.Header().Get("Content-Type"))
	assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "default-src 'none'; style-src 'unsafe-inline'; sandbox",
		rec.Header().Get("Content-Security-Policy"))
}

// Verifies: DR-0723
func TestABankWithNoCopyOfItsLogoGets404(t *testing.T) {
	s, _ := banksSite(t, withDetails())

	assert.Equal(t, http.StatusNotFound, serve(t, s.ports, http.MethodGet, "/bank-logos/6a1c4f2e-harbour").Code)
}
