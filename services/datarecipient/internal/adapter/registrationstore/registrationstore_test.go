package registrationstore_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/registrationstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

func newStore(t *testing.T) *registrationstore.Store {
	t.Helper()

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	return registrationstore.New(pool)
}

// Verifies: DR-0726, DR-0017
func TestTheStoreKeepsTheClientIDOfEachBank(t *testing.T) {
	store := newStore(t)

	_, found, err := store.Registration(t.Context(), "wattle")
	require.NoError(t, err)
	assert.False(t, found)

	require.NoError(t, store.SaveRegistration(t.Context(), "wattle", "client-of-wattle"))
	require.NoError(t, store.SaveRegistration(t.Context(), "redgum", "client-of-redgum"))

	clientID, found, err := store.Registration(t.Context(), "wattle")
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "client-of-wattle", clientID)
}

func TestASecondRegistrationOfABankIsAnError(t *testing.T) {
	store := newStore(t)
	require.NoError(t, store.SaveRegistration(t.Context(), "wattle", "first"))

	require.Error(t, store.SaveRegistration(t.Context(), "wattle", "second"))

	clientID, _, err := store.Registration(t.Context(), "wattle")
	require.NoError(t, err)
	assert.Equal(t, "first", clientID)
}
