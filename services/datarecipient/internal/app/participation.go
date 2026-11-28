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
	Banks(ctx context.Context) ([]domain.Bank, error)
	DataRecipients(ctx context.Context) ([]DataRecipient, error)
}

type BankRegistrations interface {
	EnsureEach(ctx context.Context, banks []domain.Bank) error
}

// DataRecipient is a legal entity of the Register, with the IDs of its brands.
type DataRecipient struct {
	AccreditationNumber string
	BrandIDs            []string
}

var errNotReady = errors.New("the data recipient has no list of banks or no accreditation number from the Register yet")

// Participation keeps a copy of the banks and of the accreditation number of the brand, from the Register.
type Participation struct {
	register      Register
	registrations BankRegistrations
	brandID       string
	interval      time.Duration

	mu            sync.RWMutex
	banks         []domain.Bank
	hasBanks      bool
	accreditation string
}

// NewParticipation registers at each bank after each refresh. registrations can be nil.
func NewParticipation(
	register Register, registrations BankRegistrations, brandID string, interval time.Duration,
) *Participation {
	return &Participation{register: register, registrations: registrations, brandID: brandID, interval: interval}
}

// Refresh keeps the last value of each call that fails.
func (p *Participation) Refresh(ctx context.Context) error {
	banks, banksErr := p.register.Banks(ctx)
	if banksErr == nil {
		offered := slices.DeleteFunc(slices.Clone(banks), func(b domain.Bank) bool { return !b.Offered() })

		p.mu.Lock()
		p.banks, p.hasBanks = offered, true
		p.mu.Unlock()
	}

	accreditation, recipientsErr := p.accreditationNumber(ctx)
	if recipientsErr == nil {
		p.mu.Lock()
		p.accreditation = accreditation
		p.mu.Unlock()
	}

	return errors.Join(banksErr, recipientsErr)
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

		p.registerAtBanks(ctx)

		select {
		case <-ctx.Done():
			return
		case <-time.After(p.NextRefresh(ctx, err)):
		}
	}
}

// A bank that refuses the registration gets a new attempt after the next refresh.
func (p *Participation) registerAtBanks(ctx context.Context) {
	if p.registrations == nil {
		return
	}

	if err := p.registrations.EnsureEach(ctx, p.Banks()); err != nil {
		slog.WarnContext(ctx, "the data recipient could not register at a bank; it tries again after the next refresh",
			slog.Any("error", err))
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

func (p *Participation) AccreditationNumber() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.accreditation
}
