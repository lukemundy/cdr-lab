package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type LogoSource interface {
	// Logo gives the media type of the response and at most MaxLogoBytes + 1 bytes of its body.
	Logo(ctx context.Context, uri string) (string, []byte, error)
}

// BankLogos keeps a copy of the logo of each bank in memory. A restart gets the copies again at the first refresh.
type BankLogos struct {
	source LogoSource

	mu    sync.RWMutex
	logos map[string]Logo
}

func NewBankLogos(source LogoSource) *BankLogos {
	return &BankLogos{source: source, logos: map[string]Logo{}}
}

// Copy keeps the last copy of a bank when the get fails, and removes it when the bank gives a logo that is not
// accepted, because that logo replaced the logo of the copy.
func (l *BankLogos) Copy(ctx context.Context, banks []domain.Bank) error {
	logos := map[string]Logo{}

	var errs []error

	for _, bank := range banks {
		if bank.LogoURI == "" {
			continue
		}

		mediaType, data, err := l.source.Logo(ctx, bank.LogoURI)
		if err != nil {
			if last, ok := l.Logo(bank.BrandID); ok {
				logos[bank.BrandID] = last
			}

			errs = append(errs, fmt.Errorf("get the logo of %s: %w", bank.Name, err))

			continue
		}

		logo, err := NewLogo(mediaType, data)
		if err != nil {
			errs = append(errs, fmt.Errorf("copy the logo of %s: %w", bank.Name, err))

			continue
		}

		logos[bank.BrandID] = logo
	}

	l.mu.Lock()
	l.logos = logos
	l.mu.Unlock()

	return errors.Join(errs...)
}

func (l *BankLogos) Logo(bankBrandID string) (Logo, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	logo, ok := l.logos[bankBrandID]

	return logo, ok
}

// SelectableBank is a bank of the bank selection page. With no logo, the web app shows the initial of the name.
type SelectableBank struct {
	BrandID string
	Name    string
	HasLogo bool
}

type BankSelection struct {
	Participation *Participation
	Logos         *BankLogos
}

// Banks gives the offered banks in the alphabetical sequence of their names, with no difference for case.
func (s BankSelection) Banks() []SelectableBank {
	banks := s.Participation.Banks()
	selectable := make([]SelectableBank, 0, len(banks))

	for _, bank := range banks {
		_, hasLogo := s.Logos.Logo(bank.BrandID)
		selectable = append(selectable, SelectableBank{BrandID: bank.BrandID, Name: bank.Name, HasLogo: hasLogo})
	}

	slices.SortFunc(selectable, func(a, b SelectableBank) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return selectable
}

func (s BankSelection) AccreditationNumber() string {
	return s.Participation.AccreditationNumber()
}

func (s BankSelection) Logo(bankBrandID string) (Logo, bool) {
	return s.Logos.Logo(bankBrandID)
}
