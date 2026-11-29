package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const (
	retryAfterFailure = time.Minute
	// Until the first copy, a short wait lets the data recipient become ready soon after the Register or its own public
	// listener starts.
	retryBeforeReady = 5 * time.Second
)

type Register interface {
	// Banks gives each data holder brand of the Register, in each status.
	Banks(ctx context.Context) ([]domain.Bank, error)
	DataRecipients(ctx context.Context) ([]DataRecipient, error)
	// RecipientBaseURI gives the recipient_base_uri of a new SSA of the software product.
	RecipientBaseURI(ctx context.Context) (string, error)
}

// AfterRefresh is a step that runs with the banks after each refresh, also after a refresh that fails. A step that
// fails runs again after the next refresh.
type AfterRefresh struct {
	// Name completes the log message of a failure, for example "register at each bank".
	Name string
	Run  func(ctx context.Context, banks []domain.Bank) error
}

// DataRecipient is a legal entity of the Register, with the IDs of its brands.
type DataRecipient struct {
	AccreditationNumber string
	BrandIDs            []string
}

var errNotReady = errors.New("the data recipient has no list of banks or no accreditation number from the Register yet")

// Participation keeps a copy of the banks, of the accreditation number of the brand and of the recipient base URI,
// from the Register.
type Participation struct {
	register Register
	steps    []AfterRefresh
	brandID  string
	interval time.Duration

	mu            sync.RWMutex
	banks         []domain.Bank
	brands        []domain.Bank
	hasBanks      bool
	accreditation string
	recipientURI  string
}

func NewParticipation(register Register, brandID string, interval time.Duration, steps ...AfterRefresh) *Participation {
	return &Participation{register: register, steps: steps, brandID: brandID, interval: interval}
}

// Refresh keeps the last value of each call that fails.
func (p *Participation) Refresh(ctx context.Context) error {
	banks, banksErr := p.register.Banks(ctx)
	if banksErr == nil {
		offered := slices.DeleteFunc(slices.Clone(banks), func(b domain.Bank) bool { return !b.Offered() })

		p.mu.Lock()
		p.banks, p.brands, p.hasBanks = offered, banks, true
		p.mu.Unlock()
	}

	accreditation, recipientsErr := p.accreditationNumber(ctx)
	if recipientsErr == nil {
		p.mu.Lock()
		p.accreditation = accreditation
		p.mu.Unlock()
	}

	recipientURI, ssaErr := p.register.RecipientBaseURI(ctx)
	if ssaErr == nil {
		p.mu.Lock()
		p.recipientURI = recipientURI
		p.mu.Unlock()
	}

	return errors.Join(banksErr, recipientsErr, ssaErr)
}

func (p *Participation) accreditationNumber(ctx context.Context) (string, error) {
	recipients, err := p.register.DataRecipients(ctx)
	if err != nil {
		return "", err
	}

	for _, r := range recipients {
		if slices.Contains(r.BrandIDs, p.brandID) {
			return r.AccreditationNumber, nil
		}
	}

	return "", fmt.Errorf("the Register has no data recipient brand %s", p.brandID)
}

func (p *Participation) NextRefresh(ctx context.Context, err error) time.Duration {
	switch {
	case err == nil:
		return p.interval
	case p.Ready(ctx) != nil:
		return min(p.interval, retryBeforeReady)
	default:
		return min(p.interval, retryAfterFailure)
	}
}

// Run refreshes at once, and then after each wait of NextRefresh, until ctx ends.
func (p *Participation) Run(ctx context.Context) {
	for {
		err := p.Refresh(ctx)
		if err != nil {
			slog.WarnContext(
				ctx,
				"the data recipient could not refresh its copy of the Register; it keeps the last copy",
				slog.Any("error", err),
			)
		}

		p.runSteps(ctx)

		select {
		case <-ctx.Done():
			return
		case <-time.After(p.NextRefresh(ctx, err)):
		}
	}
}

func (p *Participation) runSteps(ctx context.Context) {
	banks := p.Banks()

	for _, step := range p.steps {
		if err := step.Run(ctx, banks); err != nil {
			slog.WarnContext(ctx, "the data recipient could not "+step.Name+"; it tries again after the next refresh",
				slog.Any("error", err))
		}
	}
}

func (p *Participation) Ready(context.Context) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if !p.hasBanks || p.accreditation == "" {
		return errNotReady
	}

	return nil
}

func (p *Participation) Banks() []domain.Bank {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return slices.Clone(p.banks)
}

// Bank gives the offered bank with the brand ID.
func (p *Participation) Bank(bankBrandID string) (domain.Bank, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	i := slices.IndexFunc(p.banks, func(b domain.Bank) bool { return b.BrandID == bankBrandID })
	if i < 0 {
		return domain.Bank{}, false
	}

	return p.banks[i], true
}

func (p *Participation) AccreditationNumber() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.accreditation
}

// Brand gives the data holder brand with the ID from the last copy of the Register, in each status (DR-1220).
func (p *Participation) Brand(brandID string) (domain.Bank, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	i := slices.IndexFunc(p.brands, func(b domain.Bank) bool { return b.BrandID == brandID })
	if i < 0 {
		return domain.Bank{}, false
	}

	return p.brands[i], true
}

// RecipientBaseURI is empty until the first SSA (DR-1217).
func (p *Participation) RecipientBaseURI() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.recipientURI
}
