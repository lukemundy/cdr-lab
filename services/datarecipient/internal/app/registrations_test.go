package app_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

const redirectURI = "https://localhost:8585/connect/callback"

type memoryRegistrations struct {
	mu        sync.Mutex
	clientIDs map[string]string
}

func (m *memoryRegistrations) Registration(_ context.Context, bankBrandID string) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id, ok := m.clientIDs[bankBrandID]

	return id, ok, nil
}

func (m *memoryRegistrations) SaveRegistration(_ context.Context, bankBrandID, clientID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.clientIDs[bankBrandID]; ok {
		return errors.New("the bank has a registration")
	}

	m.clientIDs[bankBrandID] = clientID

	return nil
}

type fakeRegistrar struct {
	calls     atomic.Int32
	redirects [][]string
	mu        sync.Mutex
	fail      map[string]error
	// release, when it is not nil, holds each registration until it closes.
	release chan struct{}
}

func (f *fakeRegistrar) RegisterWith(_ context.Context, issuer string, redirectURIs []string) (string, error) {
	f.calls.Add(1)

	if f.release != nil {
		<-f.release
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.redirects = append(f.redirects, redirectURIs)
	if err := f.fail[issuer]; err != nil {
		return "", err
	}

	return "client-at-" + issuer, nil
}

func newRegistrations(registrar *fakeRegistrar) (*app.Registrations, *memoryRegistrations) {
	store := &memoryRegistrations{clientIDs: map[string]string{}}

	return app.NewRegistrations(store, registrar, redirectURI), store
}

var (
	wattleBank = domain.Bank{BrandID: "wattle", Issuer: "https://wattle-bank:8081"}
	redgumBank = domain.Bank{BrandID: "redgum", Issuer: "https://redgum-bank:8081"}
)

// Verifies: DR-0725, DR-0726, DR-0728
func TestEachBankGetsOneRegistrationWithTheRedirectURIOfTheSoftwareProduct(t *testing.T) {
	registrar := &fakeRegistrar{}
	registrations, store := newRegistrations(registrar)

	require.NoError(t, registrations.EnsureEach(t.Context(), []domain.Bank{wattleBank, redgumBank}))
	require.NoError(t, registrations.EnsureEach(t.Context(), []domain.Bank{wattleBank, redgumBank}))

	assert.Equal(t, int32(2), registrar.calls.Load(), "the second time, each bank has a registration")
	assert.Equal(t, map[string]string{
		"wattle": "client-at-https://wattle-bank:8081",
		"redgum": "client-at-https://redgum-bank:8081",
	}, store.clientIDs)

	for _, uris := range registrar.redirects {
		assert.Equal(t, []string{redirectURI}, uris)
	}
}

// Verifies: DR-0727
func TestTwoRegistrationsAtTheSameTimeAtOneBankGiveOneRegistration(t *testing.T) {
	registrar := &fakeRegistrar{release: make(chan struct{})}
	registrations, store := newRegistrations(registrar)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			_, err := registrations.Ensure(t.Context(), wattleBank)
			assert.NoError(t, err)
		})
	}

	require.Eventually(t, func() bool { return registrar.calls.Load() >= 1 }, 5*time.Second, 10*time.Millisecond)
	close(registrar.release)
	wg.Wait()

	assert.Equal(t, int32(1), registrar.calls.Load())
	assert.Len(t, store.clientIDs, 1)
}

// Verifies: DR-0729
func TestAFailedRegistrationKeepsNoRegistrationAndDoesNotStopTheOtherBanks(t *testing.T) {
	refused := errors.New("invalid_software_statement")
	registrar := &fakeRegistrar{fail: map[string]error{wattleBank.Issuer: refused}}
	registrations, store := newRegistrations(registrar)

	err := registrations.EnsureEach(t.Context(), []domain.Bank{wattleBank, redgumBank})

	require.ErrorIs(t, err, refused)
	assert.Equal(t, map[string]string{"redgum": "client-at-https://redgum-bank:8081"}, store.clientIDs)

	delete(registrar.fail, wattleBank.Issuer)
	require.NoError(t, registrations.EnsureEach(t.Context(), []domain.Bank{wattleBank, redgumBank}))
	assert.Len(t, store.clientIDs, 2)
}
