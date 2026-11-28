package linkjobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/pkg/platform/jobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/linkjobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

type deletions struct {
	done chan struct{}
	err  error
	// resets is the number of deletions of the password resets.
	resets int
}

func (d *deletions) DeleteEndedSignUps(context.Context) (int64, error) {
	d.done <- struct{}{}

	return 0, d.err
}

func (d *deletions) DeleteEndedPasswordResets(context.Context) (int64, error) {
	d.resets++

	return 0, d.err
}

// Verifies: DR-0338, DR-0445
func TestTheDeletionRunsAtTheStartAndThenAtEachInterval(t *testing.T) {
	assert.LessOrEqual(t, linkjobs.Interval, 24*time.Hour)

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	signUps := &deletions{done: make(chan struct{}, 10)}
	workers := river.NewWorkers()
	river.AddWorker(workers, linkjobs.Worker{SignUps: signUps, Resets: signUps})
	client, err := jobs.NewWorkerClient(pool, workers, linkjobs.PeriodicJob(time.Second))
	require.NoError(t, err)
	require.NoError(t, client.Start(t.Context()))
	t.Cleanup(func() { _ = client.StopAndCancel(context.WithoutCancel(t.Context())) })

	for i := range 2 {
		select {
		case <-signUps.done:
		case <-time.After(10 * time.Second):
			t.Fatalf("deletion %d did not occur", i+1)
		}
	}
}

func TestAFailedDeletionHasNoNewAttemptBecauseTheNextIntervalTriesAgain(t *testing.T) {
	opts := linkjobs.Args{}.InsertOpts()

	assert.Equal(t, 1, opts.MaxAttempts)
	assert.True(t, opts.UniqueOpts.ByArgs)
	assert.NotContains(t, opts.UniqueOpts.ByState, rivertype.JobStateCompleted)
}

func TestAFailedDeletionGivesRiverNoTextOfTheError(t *testing.T) {
	signUps := &deletions{done: make(chan struct{}, 1), err: errors.New(`delete where email_key = 'name@example.test'`)}

	err := linkjobs.Worker{SignUps: signUps, Resets: signUps}.Work(
		t.Context(), &river.Job[linkjobs.Args]{JobRow: &rivertype.JobRow{Attempt: 1}},
	)

	require.EqualError(
		t,
		err,
		"the ended sign_up links were not deleted\nthe ended password_reset links were not deleted",
	)
	assert.Equal(t, 1, signUps.resets, "a failed deletion of the sign-ups does not stop the deletion of the resets")
}
