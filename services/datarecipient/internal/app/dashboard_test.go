package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

var (
	dashboardNow = time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	givenAt      = dashboardNow.Add(-48 * time.Hour)
)

func authorisedRecord(expiresAt time.Time) app.ConsentRecord {
	return app.ConsentRecord{
		ConsentID: "c-1", BankBrandID: "wattle", GivenAt: givenAt, SharingDays: 90, ConsentVersion: 1,
		AuthorisedAt: new(givenAt.Add(time.Minute)), ExpiresAt: new(expiresAt),
	}
}

// Verifies: DR-1157, DR-1160, DR-1162, DR-1163, DR-1164, DR-1165, DR-1166, DR-1167
func TestTheStatusOfAConsentIsItsStateAtTheTimeOfTheRequest(t *testing.T) {
	later := dashboardNow.Add(24 * time.Hour)
	earlier := dashboardNow.Add(-time.Hour)
	notGranted := givenAt.Add(30 * time.Minute)

	needsAttention := authorisedRecord(later)
	needsAttention.NeedsAttention = true

	expired := authorisedRecord(earlier)
	expired.ExpiredAt = new(earlier)

	withdrawn := authorisedRecord(later)
	withdrawn.WithdrawnAt = new(earlier)

	withdrawnPending := app.ConsentRecord{GivenAt: givenAt, WithdrawnAt: new(earlier)}

	endedByBank := authorisedRecord(later)
	endedByBank.CollectionEndedAt = new(earlier)

	endedNeedsAttention := endedByBank
	endedNeedsAttention.NeedsAttention = true

	endedWithdrawn := endedByBank
	endedWithdrawn.WithdrawnAt = new(dashboardNow.Add(-time.Minute))

	endedExpired := authorisedRecord(earlier)
	endedExpired.CollectionEndedAt = new(earlier.Add(-time.Hour))

	tests := []struct {
		name    string
		record  app.ConsentRecord
		status  app.ConsentStatus
		endedAt *time.Time
	}{
		{"in the flow", app.ConsentRecord{GivenAt: givenAt}, app.StatusWaiting, nil},
		{"authorised", authorisedRecord(later), app.StatusActive, nil},
		{"needs attention", needsAttention, app.StatusNeedsAttention, nil},
		{"expired", expired, app.StatusExpired, new(earlier)},
		{"after the expiry, before the record of the end", authorisedRecord(earlier), app.StatusExpired, new(earlier)},
		{"withdrawn", withdrawn, app.StatusWithdrawn, new(earlier)},
		{"withdrawn in the flow", withdrawnPending, app.StatusWithdrawn, new(earlier)},
		// Verifies: DR-1254
		{"ended by the bank", endedByBank, app.StatusEndedByBank, nil},
		// Verifies: DR-1259
		{"ended by the bank after it needed attention", endedNeedsAttention, app.StatusEndedByBank, nil},
		// Verifies: DR-1247
		{"withdrawn after the bank ended it", endedWithdrawn, app.StatusWithdrawn, endedWithdrawn.WithdrawnAt},
		{"expired after the bank ended it", endedExpired, app.StatusExpired, new(earlier)},
		{
			"not authorised",
			app.ConsentRecord{GivenAt: givenAt, NotAuthorisedAt: new(notGranted)},
			app.StatusNotConnected, new(notGranted),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, endedAt := tt.record.StatusAt(dashboardNow)

			assert.Equal(t, tt.status, status)
			assert.Equal(t, tt.endedAt, endedAt)
		})
	}
}

// Verifies: DR-1160, DR-1192
func TestTheDashboardGivesEachConsentOfTheMemberWithItsStatusAtTheTimeOfTheRequest(t *testing.T) {
	data := newCollectedData()
	data.records = []app.ConsentRecord{authorisedRecord(dashboardNow.Add(-time.Minute))}
	consents := app.Consents{Connections: data, Now: func() time.Time { return dashboardNow }}

	summaries, err := consents.Dashboard(context.Background(), member)

	require.NoError(t, err)
	require.Len(t, summaries, 1)
	assert.Equal(t, app.StatusExpired, summaries[0].Status)
	assert.Equal(t, new(dashboardNow.Add(-time.Minute)), summaries[0].EndedAt)
	assert.Equal(t, data.records[0], summaries[0].ConsentRecord)

	other, err := consents.Dashboard(context.Background(), member+1)

	require.NoError(t, err)
	assert.Empty(t, other)
}

func TestTheDashboardGivesTheErrorOfTheStore(t *testing.T) {
	data := newCollectedData()
	data.err = errors.New("down")
	consents := app.Consents{Connections: data, Now: func() time.Time { return dashboardNow }}

	_, err := consents.Dashboard(context.Background(), member)

	require.ErrorIs(t, err, data.err)
}
