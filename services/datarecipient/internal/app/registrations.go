package app

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type RegistrationStore interface {
	// Registration returns false when the software product has no registration at the bank.
	Registration(ctx context.Context, bankBrandID string) (string, bool, error)
	SaveRegistration(ctx context.Context, bankBrandID, clientID string) error
}

type Registrar interface {
	RegisterWith(ctx context.Context, issuer string, redirectURIs []string) (string, error)
}

// Registrations gives the client ID of the registration of the software product at each bank.
type Registrations struct {
	store       RegistrationStore
	registrar   Registrar
	redirectURI string

	mu    sync.Mutex
	banks map[string]*sync.Mutex
}

func NewRegistrations(store RegistrationStore, registrar Registrar, redirectURI string) *Registrations {
	return &Registrations{store: store, registrar: registrar, redirectURI: redirectURI, banks: map[string]*sync.Mutex{}}
}

// Ensure registers at the bank when the software product has no registration there. A registration that fails keeps
// nothing, so that the next call tries again.
func (r *Registrations) Ensure(ctx context.Context, bank domain.Bank) (string, error) {
	lock := r.lock(bank.BrandID)
	lock.Lock()
	defer lock.Unlock()

	clientID, found, err := r.store.Registration(ctx, bank.BrandID)
	if err != nil {
		return "", fmt.Errorf("read the registration at %s: %w", bank.Name, err)
	}

	if found {
		return clientID, nil
	}

	if clientID, err = r.registrar.RegisterWith(ctx, bank.Issuer, []string{r.redirectURI}); err != nil {
		return "", fmt.Errorf("register at %s: %w", bank.Name, err)
	}

	if err := r.store.SaveRegistration(ctx, bank.BrandID, clientID); err != nil {
		return "", fmt.Errorf("save the registration at %s: %w", bank.Name, err)
	}

	return clientID, nil
}

func (r *Registrations) EnsureEach(ctx context.Context, banks []domain.Bank) error {
	var errs []error

	for _, bank := range banks {
		if _, err := r.Ensure(ctx, bank); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

// lock gives one lock for each bank, so that two flows at one bank give one registration.
func (r *Registrations) lock(bankBrandID string) *sync.Mutex {
	r.mu.Lock()
	defer r.mu.Unlock()

	lock, ok := r.banks[bankBrandID]
	if !ok {
		lock = &sync.Mutex{}
		r.banks[bankBrandID] = lock
	}

	return lock
}
