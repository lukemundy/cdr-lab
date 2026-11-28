package signupjobs_test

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
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/signupjobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

type deletions struct {
	done chan struct{}
	err  error
}

func (d *deletions) DeleteEndedSignUps(context.Context) (int64, error) {
	d.done <- struct{}{}

	return 0, d.err
}

// Verifies: DR-0338
func TestTheDeletionRunsAtTheStartAndThenAtEachInterval(t *testing.T) {
	assert.LessOrEqual(t, signupjobs.Interval, 24*time.Hour)

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	signUps := &deletions{done: make(chan struct{}, 10)}
	workers := river.NewWorkers()
	river.AddWorker(workers, signupjobs.Worker{SignUps: signUps})
	client, err := jobs.NewWorkerClient(pool, workers, signupjobs.PeriodicJob(time.Second))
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
	opts := signupjobs.Args{}.InsertOpts()

	assert.Equal(t, 1, opts.MaxAttempts)
	assert.True(t, opts.UniqueOpts.ByArgs)
	assert.NotContains(t, opts.UniqueOpts.ByState, rivertype.JobStateCompleted)
}

func TestAFailedDeletionGivesRiverNoTextOfTheError(t *testing.T) {
	signUps := &deletions{done: make(chan struct{}, 1), err: errors.New(`delete where email_key = 'name@example.test'`)}

	err := signupjobs.Worker{SignUps: signUps}.Work(
		t.Context(), &river.Job[signupjobs.Args]{JobRow: &rivertype.JobRow{Attempt: 1}},
	)

	require.EqualError(t, err, "the ended sign-ups were not deleted")
}
