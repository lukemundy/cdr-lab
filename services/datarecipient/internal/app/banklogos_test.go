package app_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const logoSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"/>`

type served struct {
	mediaType string
	data      []byte
	err       error
}

type fakeLogoSource struct {
	mu    sync.Mutex
	logos map[string]served
	calls []string
}

func (f *fakeLogoSource) Logo(_ context.Context, uri string) (string, []byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, uri)
	s, ok := f.logos[uri]

	if !ok {
		return "", nil, errors.New("not found")
	}

	return s.mediaType, s.data, s.err
}

func (f *fakeLogoSource) serve(uri string, s served) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.logos[uri] = s
}

var (
	wattleLogo = domain.Bank{BrandID: "wattle", Name: "Wattle Bank", LogoURI: "https://wattle-bank:8081/brand/logo.svg"}
	redgumLogo = domain.Bank{BrandID: "redgum", Name: "Redgum Bank", LogoURI: "https://redgum-bank:8081/brand/logo.svg"}
)

func newLogoSource() *fakeLogoSource {
	return &fakeLogoSource{logos: map[string]served{
		wattleLogo.LogoURI: {mediaType: "image/svg+xml", data: []byte(logoSVG)},
		redgumLogo.LogoURI: {mediaType: "text/html", data: []byte("<html></html>")},
	}}
}

// Verifies: DR-0721, DR-0723
func TestTheDataRecipientKeepsACopyOfEachLogoThatIsAnSVGOrAPNG(t *testing.T) {
	logos := app.NewBankLogos(newLogoSource())

	err := logos.Copy(t.Context(), []domain.Bank{wattleLogo, redgumLogo})

	require.ErrorIs(t, err, app.ErrLogoNotAccepted)

	logo, ok := logos.Logo("wattle")
	require.True(t, ok)
	assert.Equal(t, app.Logo{MediaType: "image/svg+xml", Data: []byte(logoSVG)}, logo)

	_, ok = logos.Logo("redgum")
	assert.False(t, ok, "a logo that is not an SVG or a PNG")
}

// Verifies: DR-0721
func TestACopyThatFailsKeepsTheLastLogoAndALogoThatIsRefusedRemovesIt(t *testing.T) {
	source := newLogoSource()
	logos := app.NewBankLogos(source)
	require.NoError(t, logos.Copy(t.Context(), []domain.Bank{wattleLogo}))

	source.serve(wattleLogo.LogoURI, served{err: errors.New("the bank is not available")})
	require.Error(t, logos.Copy(t.Context(), []domain.Bank{wattleLogo}))
	_, ok := logos.Logo("wattle")
	assert.True(t, ok, "the last copy after a failed get")

	source.serve(wattleLogo.LogoURI, served{mediaType: "image/jpeg", data: []byte{0xff, 0xd8}})
	require.Error(t, logos.Copy(t.Context(), []domain.Bank{wattleLogo}))
	_, ok = logos.Logo("wattle")
	assert.False(t, ok, "no copy after a refused logo")
}

func TestABankThatIsNotInTheListOrHasNoLogoURIHasNoCopy(t *testing.T) {
	source := newLogoSource()
	logos := app.NewBankLogos(source)
	require.NoError(t, logos.Copy(t.Context(), []domain.Bank{wattleLogo}))

	noLogo := domain.Bank{BrandID: "kestrel", Name: "Kestrel Bank"}
	require.NoError(t, logos.Copy(t.Context(), []domain.Bank{noLogo}))

	_, ok := logos.Logo("wattle")
	assert.False(t, ok)
	_, ok = logos.Logo("kestrel")
	assert.False(t, ok)
	assert.Equal(t, []string{wattleLogo.LogoURI}, source.calls)
}

// Verifies: DR-0801, DR-0723
func TestTheBankSelectionListsTheOfferedBanksInTheSequenceOfTheirNames(t *testing.T) {
	register := newRegister()
	register.banks = []domain.Bank{
		{
			BrandID: "wattle", Name: "Wattle Bank", Status: "ACTIVE", Industries: []string{"banking"},
			LogoURI: wattleLogo.LogoURI,
		},
		{BrandID: "closed", Name: "Acacia Bank", Status: "INACTIVE", Industries: []string{"banking"}},
		{BrandID: "harbour", Name: "harbour bank", Status: "ACTIVE", Industries: []string{"banking"}},
		{BrandID: "kestrel", Name: "Kestrel Bank", Status: "ACTIVE", Industries: []string{"banking"}},
	}
	participation := app.NewParticipation(register, brandID, time.Hour)
	require.NoError(t, participation.Refresh(t.Context()))

	logos := app.NewBankLogos(newLogoSource())
	require.NoError(t, logos.Copy(t.Context(), participation.Banks()))

	selection := app.BankSelection{Participation: participation, Logos: logos}

	assert.Equal(t, []app.SelectableBank{
		{BrandID: "harbour", Name: "harbour bank"},
		{BrandID: "kestrel", Name: "Kestrel Bank"},
		{BrandID: "wattle", Name: "Wattle Bank", HasLogo: true},
	}, selection.Banks())
}
