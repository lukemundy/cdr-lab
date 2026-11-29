package jtistore_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/authserver/jtistore"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
)

const table = "consumed_jtis"

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool := databasetest.New(t)
	_, err := pool.Exec(t.Context(), `
		CREATE TABLE consumed_jtis (jti text PRIMARY KEY, keep_until timestamptz NOT NULL);
		CREATE INDEX consumed_jtis_keep_until_idx ON consumed_jtis (keep_until);`)
	require.NoError(t, err)

	return pool
}

// Verifies: AUTH-0255
func TestAJTIIsConsumedOneTime(t *testing.T) {
	store := jtistore.New(newPool(t), table, time.Hour)

	require.NoError(t, store.Consume(t.Context(), "jti-1"))
	require.NoError(t, store.Consume(t.Context(), "jti-2"))

	assert.ErrorIs(t, store.Consume(t.Context(), "jti-1"), authserver.ErrJTIUsed)
}

// Verifies: AUTH-0255
func TestAJTIStaysConsumedForANewStore(t *testing.T) {
	pool := newPool(t)
	require.NoError(t, jtistore.New(pool, table, time.Hour).Consume(t.Context(), "jti-1"))

	assert.ErrorIs(t, jtistore.New(pool, table, time.Hour).Consume(t.Context(), "jti-1"), authserver.ErrJTIUsed)
}

// Verifies: AUTH-0256
func TestAJTIStaysConsumedForTheRetention(t *testing.T) {
	pool := newPool(t)
	store := jtistore.New(pool, table, 2*time.Hour)
	require.NoError(t, store.Consume(t.Context(), "jti-1"))

	_, err := pool.Exec(t.Context(), "UPDATE consumed_jtis SET keep_until = keep_until - interval '119 minutes'")
	require.NoError(t, err)

	assert.ErrorIs(t, store.Consume(t.Context(), "jti-1"), authserver.ErrJTIUsed)
}

// Verifies: AUTH-0256
func TestAJTIThatIsOlderThanTheRetentionCanBeConsumedAgain(t *testing.T) {
	pool := newPool(t)
	store := jtistore.New(pool, table, 2*time.Hour)
	require.NoError(t, store.Consume(t.Context(), "jti-1"))

	_, err := pool.Exec(t.Context(), "UPDATE consumed_jtis SET keep_until = keep_until - interval '121 minutes'")
	require.NoError(t, err)

	assert.NoError(t, store.Consume(t.Context(), "jti-1"))
}

// Verifies: AUTH-0255, AUTH-0256
func TestAJTIIsConsumedOneTimeUntilTheTimeOfTheService(t *testing.T) {
	store := jtistore.New(newPool(t), table, time.Minute)
	keepUntil := time.Now().Add(3 * time.Hour)

	require.NoError(t, store.ConsumeUntil(t.Context(), "jti-1", keepUntil))

	require.ErrorIs(t, store.ConsumeUntil(t.Context(), "jti-1", keepUntil), authserver.ErrJTIUsed)
	assert.ErrorIs(t, store.Consume(t.Context(), "jti-1"), authserver.ErrJTIUsed)
}

// Verifies: AUTH-0256
func TestAJTIAfterTheTimeOfTheServiceCanBeConsumedAgain(t *testing.T) {
	store := jtistore.New(newPool(t), table, time.Minute)
	require.NoError(t, store.ConsumeUntil(t.Context(), "jti-1", time.Now().Add(-time.Second)))

	assert.NoError(t, store.ConsumeUntil(t.Context(), "jti-1", time.Now().Add(10*time.Minute)))
}

func TestTheStoreDeletesTheJTIsThatItNoLongerKeeps(t *testing.T) {
	pool := newPool(t)
	store := jtistore.New(pool, table, time.Hour)
	require.NoError(t, store.ConsumeUntil(t.Context(), "old", time.Now().Add(-time.Minute)))

	require.NoError(t, store.Consume(t.Context(), "new"))

	var jtis []string
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT array_agg(jti) FROM consumed_jtis").Scan(&jtis))
	assert.Equal(t, []string{"new"}, jtis)
}
