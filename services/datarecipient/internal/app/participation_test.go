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

const brandID = "dbf04ed4-2e24-4899-80ba-b63a9b09e1c6"

var (
	wattle = domain.Bank{BrandID: "wattle", Status: "ACTIVE", Industries: []string{"banking"}}
	closed = domain.Bank{BrandID: "closed", Status: "INACTIVE", Industries: []string{"banking"}}
)

type fakeRegister struct {
	mu            sync.Mutex
	banks         []domain.Bank
	banksErr      error
	recipients    []app.DataRecipient
	recipientsErr error
}

func (f *fakeRegister) Banks(context.Context) ([]domain.Bank, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.banks, f.banksErr
}

func (f *fakeRegister) DataRecipients(context.Context) ([]app.DataRecipient, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.recipients, f.recipientsErr
}

func newRegister() *fakeRegister {
	return &fakeRegister{
		banks: []domain.Bank{wattle, closed},
		//nolint:gosec // G101 reads the field AccreditationNumber as a credential
		recipients: []app.DataRecipient{
			{AccreditationNumber: "ADR-OTHER-0001", BrandIDs: []string{"other"}},
			{AccreditationNumber: "ADR-SRL-0001", BrandIDs: []string{brandID}},
		},
	}
}

func newParticipation(register *fakeRegister) *app.Participation {
	return app.NewParticipation(register, nil, brandID, time.Minute)
}

// Verifies: DR-0715, DR-0716, DR-0719
func TestARefreshGivesTheOfferedBanksAndTheAccreditationNumberOfTheBrand(t *testing.T) {
	p := newParticipation(newRegister())

	require.NoError(t, p.Refresh(t.Context()))

	assert.Equal(t, []domain.Bank{wattle}, p.Banks())
	assert.Equal(t, "ADR-SRL-0001", p.AccreditationNumber())
}

// Verifies: DR-0720
func TestTheDataRecipientIsNotReadyUntilItHasTheBanksAndTheAccreditationNumber(t *testing.T) {
	register := newRegister()
	register.recipientsErr = errors.New("the Register is not available")
	p := newParticipation(register)

	require.Error(t, p.Ready(t.Context()), "before a refresh")

	require.Error(t, p.Refresh(t.Context()))
	require.Error(t, p.Ready(t.Context()), "with the banks only")

	register.recipientsErr = nil

	require.NoError(t, p.Refresh(t.Context()))
	require.NoError(t, p.Ready(t.Context()))
}

func TestARefreshFailsWhenTheRegisterHasNoBrandOfTheInstance(t *testing.T) {
	register := newRegister()
	register.recipients = register.recipients[:1]

	err := newParticipation(register).Refresh(t.Context())

	require.ErrorContains(t, err, brandID)
}

// Verifies: DR-0717, DR-0718
func TestAFailedRefreshKeepsTheLastValuesAndTriesAgainAfterOneMinute(t *testing.T) {
	register := newRegister()
	p := app.NewParticipation(register, nil, brandID, 6*time.Hour)
	require.NoError(t, p.Refresh(t.Context()))

	assert.Equal(t, 6*time.Hour, p.NextRefresh(t.Context(), nil))

	register.banksErr = errors.New("the Register is not available")
	register.recipientsErr = errors.New("the Register is not available")
	err := p.Refresh(t.Context())

	require.Error(t, err)
	assert.Equal(t, []domain.Bank{wattle}, p.Banks())
	assert.Equal(t, "ADR-SRL-0001", p.AccreditationNumber())
	assert.Equal(t, time.Minute, p.NextRefresh(t.Context(), err))

	// The accreditation number changes at the next refresh too.
	register.banksErr, register.recipientsErr = nil, nil
	register.recipients[1].AccreditationNumber = "ADR-SRL-0002"

	require.NoError(t, p.Refresh(t.Context()))
	assert.Equal(t, "ADR-SRL-0002", p.AccreditationNumber())
}

// Verifies: DR-0732
func TestBeforeTheFirstCopyAFailedRefreshTriesAgainAfter5Seconds(t *testing.T) {
	register := newRegister()
	register.banksErr = errors.New("the Register is not available")
	p := app.NewParticipation(register, nil, brandID, 6*time.Hour)

	err := p.Refresh(t.Context())

	require.Error(t, err)
	assert.Equal(t, 5*time.Second, p.NextRefresh(t.Context(), err))
}

func TestAShortIntervalIsAlsoTheIntervalAfterAFailure(t *testing.T) {
	p := app.NewParticipation(newRegister(), nil, brandID, 2*time.Second)

	assert.Equal(t, 2*time.Second, p.NextRefresh(t.Context(), errors.New("the Register is not available")))
}

type recordedRegistrations struct {
	banks  chan []domain.Bank
	cancel context.CancelFunc
}

func (r recordedRegistrations) EnsureEach(_ context.Context, banks []domain.Bank) error {
	r.banks <- banks

	r.cancel()

	return nil
}

// Verifies: DR-0725
func TestEachRefreshRegistersAtTheOfferedBanks(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	registrations := recordedRegistrations{banks: make(chan []domain.Bank, 1), cancel: cancel}

	app.NewParticipation(newRegister(), registrations, brandID, time.Hour).Run(ctx)

	assert.Equal(t, []domain.Bank{wattle}, <-registrations.banks)
}
