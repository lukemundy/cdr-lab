package consentstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Verifies: DR-1158, DR-1170, DR-1171, DR-1173, DR-1192
func TestTheConsentRecordsOfAMemberAreEachConsentTheNewestFirst(t *testing.T) {
	_, events, store := newStores(t)

	give(t, events, first)

	expiresAt := startedAt.Add(90 * 24 * time.Hour)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
		CDRArrangementID: "arr-first", ExpiresAt: expiresAt,
	}))

	for _, started := range []time.Time{startedAt, startedAt.Add(24 * time.Hour)} {
		require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordCollection{
			StartedAt: started, EndedAt: started.Add(time.Second), Trigger: domain.TriggerScheduled,
		}))
	}

	give(t, events, second)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, second, domain.RefuseAuthorisation{
		ErrorCode: "access_denied",
	}))

	records, err := store.ConsentRecords(t.Context(), 42)

	require.NoError(t, err)
	require.Len(t, records, 2)

	refused, authorised := records[0], records[1]
	assert.Equal(t, second, refused.ConsentID)
	assert.NotNil(t, refused.NotAuthorisedAt)
	assert.Nil(t, refused.AuthorisedAt)
	assert.Zero(t, refused.Collections)

	assert.Equal(t, first, authorised.ConsentID)
	assert.Equal(t, "wattle", authorised.BankBrandID)
	assert.Equal(t, 90, authorised.SharingDays)
	assert.Equal(t, 1, authorised.ConsentVersion)
	assert.False(t, authorised.TransactionsShared)
	assert.False(t, authorised.GivenAt.IsZero())
	require.NotNil(t, authorised.ExpiresAt)
	assert.True(t, expiresAt.Equal(*authorised.ExpiresAt))
	assert.Equal(t, 2, authorised.Collections)
	require.NotNil(t, authorised.FirstCollectedAt)
	require.NotNil(t, authorised.LastCollectedAt)
	assert.True(t, startedAt.Add(time.Second).Equal(*authorised.FirstCollectedAt))
	assert.True(t, startedAt.Add(24*time.Hour+time.Second).Equal(*authorised.LastCollectedAt))
	assert.Nil(t, authorised.NotAuthorisedAt)

	others, err := store.ConsentRecords(t.Context(), 7)
	require.NoError(t, err)
	assert.Empty(t, others)
}

// Verifies: DR-1165, DR-1175
func TestTheConsentRecordOfAnExpiredConsentHasItsEndAndItsDeletion(t *testing.T) {
	_, events, store := newStores(t)

	give(t, events, first)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
		CDRArrangementID: "arr-first", ExpiresAt: startedAt,
	}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ExpireConsent{At: startedAt}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordDataDeletion{}))

	records, err := store.ConsentRecords(t.Context(), 42)

	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotNil(t, records[0].ExpiredAt)
	assert.True(t, startedAt.Equal(*records[0].ExpiredAt))
	assert.NotNil(t, records[0].DataDeletedAt)
	assert.Nil(t, records[0].FirstCollectedAt)
}

// Verifies: DR-1250, DR-0835, DR-1243
func TestTheConsentRecordOfAConsentThatExpiredAfterANoticeStaysAfterTheDeletion(t *testing.T) {
	pool, events, store := newStores(t)
	connect(t, events, first)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordNotice{
		BankBrandID: "wattle", At: startedAt,
	}))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.ExpireConsent{At: expiry}))
	require.NoError(t, store.DeleteConnectionData(t.Context(), first))
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RecordDataDeletion{}))

	records, err := store.ConsentRecords(t.Context(), 42)

	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotNil(t, records[0].ExpiredAt)
	assert.True(t, expiry.Equal(*records[0].ExpiredAt), "the expiry has the expiry time")
	assert.NotNil(t, records[0].DataDeletedAt)

	var collectionEndedAt time.Time
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT collection_ended_at FROM consents").Scan(&collectionEndedAt))
	assert.True(t, startedAt.Equal(collectionEndedAt))
}

// Verifies: DR-1167
func TestTheConsentRecordOfAnExpiredFlowHasTheEndOfTheFlow(t *testing.T) {
	_, events, store := newStores(t)

	give(t, events, first)

	endedAt := startedAt.Add(30 * time.Minute)
	require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.RefuseAuthorisation{
		ErrorCode: domain.FlowExpired, EndedAt: endedAt,
	}))

	records, err := store.ConsentRecords(t.Context(), 42)

	require.NoError(t, err)
	require.Len(t, records, 1)
	require.NotNil(t, records[0].NotAuthorisedAt)
	assert.True(t, endedAt.Equal(*records[0].NotAuthorisedAt))
}

// Verifies: DR-1166
func TestTheConsentRecordOfAWithdrawnConsentHasTheTimeOfTheWithdrawal(t *testing.T) {
	for _, withdrawal := range []domain.WithdrawConsent{
		{Method: domain.WithdrawnOnDashboard},
		{Method: domain.WithdrawnByReplacement, ReplacedBy: "consent-new"},
	} {
		t.Run(string(withdrawal.Method), func(t *testing.T) {
			_, events, store := newStores(t)

			give(t, events, first)
			require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, domain.GrantAuthorisation{
				CDRArrangementID: "arr-first", ExpiresAt: startedAt.Add(90 * 24 * time.Hour),
			}))

			withdrawnAt := startedAt.Add(time.Hour)
			withdrawal.At = withdrawnAt
			require.NoError(t, app.ConsentType.Execute(t.Context(), events, first, withdrawal))

			records, err := store.ConsentRecords(t.Context(), 42)

			require.NoError(t, err)
			require.Len(t, records, 1)
			require.NotNil(t, records[0].WithdrawnAt)
			assert.True(t, withdrawnAt.Equal(*records[0].WithdrawnAt))
		})
	}
}
