package eventstore_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
)

// written gives a write that adds a row to the table written and then gives failure, and the function that gives
// the rows of the table.
func written(t *testing.T, pool *pgxpool.Pool, failure error) (eventstore.Write, func() []string) {
	t.Helper()

	_, execErr := pool.Exec(t.Context(), "CREATE TABLE written (value text)")
	require.NoError(t, execErr)

	write := func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO written VALUES ('the write')"); err != nil {
			return err
		}

		return failure
	}

	rows := func() []string {
		r, err := pool.Query(t.Context(), "SELECT value FROM written")
		require.NoError(t, err)
		values, err := pgx.CollectRows(r, pgx.RowTo[string])
		require.NoError(t, err)

		return values
	}

	return write, rows
}

func TestAnAppendWithAWriteCommitsTheWriteWithTheEvents(t *testing.T) {
	store, pool := newStore(t)
	write, rows := written(t, pool, nil)

	err := store.Append(eventstore.WithWrite(t.Context(), write), appendTo("c-1", 0, event("Incremented", `{"by": 1}`)))

	require.NoError(t, err)
	assert.Equal(t, 1, countRows(t, pool))
	assert.Equal(t, []string{"the write"}, rows())
}

func TestAnAppendAddsNoEventsWhenTheWriteFails(t *testing.T) {
	store, pool := newStore(t)
	errWrite := errors.New("write failed")
	write, rows := written(t, pool, errWrite)

	err := store.Append(eventstore.WithWrite(t.Context(), write), appendTo("c-1", 0, event("Incremented", `{"by": 1}`)))

	require.ErrorIs(t, err, errWrite)
	assert.Equal(t, 0, countRows(t, pool))
	assert.Empty(t, rows())
}

func TestAnAppendWithAVersionConflictCommitsNoWrite(t *testing.T) {
	store, pool := newStore(t)
	write, rows := written(t, pool, nil)
	require.NoError(t, store.Append(t.Context(), appendTo("c-1", 0, event("Incremented", `{"by": 1}`))))

	err := store.Append(eventstore.WithWrite(t.Context(), write), appendTo("c-1", 0, event("Incremented", `{"by": 1}`)))

	require.ErrorIs(t, err, eventsourcing.ErrVersionConflict)
	assert.Empty(t, rows())
}

func TestACommandThatHandleRefusesRunsNoWrite(t *testing.T) {
	store, pool := newStore(t)
	write, rows := written(t, pool, nil)
	errRefused := errors.New("refused")
	refuse := eventsourcing.AggregateType[int, string, string]{
		StreamType: "counter",
		Handle:     func(int, string) ([]string, error) { return nil, errRefused },
		Apply:      func(s int, _ string) int { return s },
		Codec:      eventsourcing.NewJSONCodec[string](),
	}

	err := refuse.Execute(eventstore.WithWrite(t.Context(), write), store, "c-1", "increment")

	require.ErrorIs(t, err, errRefused)
	assert.Empty(t, rows())
}

func TestAnAppendWithNoWriteInTheContextRunsNoWrite(t *testing.T) {
	store, pool := newStore(t)
	_, rows := written(t, pool, nil)

	require.NoError(t, store.Append(t.Context(), appendTo("c-1", 0, event("Incremented", `{"by": 1}`))))

	assert.Empty(t, rows())
}
