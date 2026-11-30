package consentjobs_test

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
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/consentjobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

type ends struct {
	done        chan struct{}
	err         error
	consents    int
	withdrawals int
	notices     int
	sends       int
	ninetyDays  int
}

func (e *ends) SendNinetyDay(context.Context) (int, error) {
	e.ninetyDays++

	return 0, e.err
}

func (e *ends) SendAllDue(context.Context) (int, error) {
	e.sends++

	return 0, e.err
}

func (e *ends) ExpireFlows(context.Context) (int, error) {
	e.done <- struct{}{}

	return 0, e.err
}

func (e *ends) ExpireConsents(context.Context) (int, error) {
	e.consents++

	return 0, e.err
}

func (e *ends) EndWithdrawals(context.Context) (int, error) {
	e.withdrawals++

	return 0, e.err
}

func (e *ends) EndNoticedCollections(context.Context) (int, error) {
	e.notices++

	return 0, e.err
}

// Verifies: DR-0835, DR-0837, DR-0922, DR-1246, DR-1281, DR-1287
func TestTheEndRunsAtTheStartAndThenAtEachInterval(t *testing.T) {
	assert.LessOrEqual(t, consentjobs.Interval+30*time.Minute, time.Hour)
	assert.LessOrEqual(t, consentjobs.Interval, 5*time.Minute, "a notification that did not go goes within 5 minutes")

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	e := &ends{done: make(chan struct{}, 10)}
	workers := river.NewWorkers()
	river.AddWorker(workers, consentjobs.Worker{Ends: e, Notifications: e})
	client, err := jobs.NewWorkerClient(pool, workers, consentjobs.PeriodicJob(time.Second))
	require.NoError(t, err)
	require.NoError(t, client.Start(t.Context()))
	t.Cleanup(func() { _ = client.StopAndCancel(context.WithoutCancel(t.Context())) })

	for i := range 2 {
		select {
		case <-e.done:
		case <-time.After(10 * time.Second):
			t.Fatalf("end %d did not occur", i+1)
		}
	}
}

func TestAFailedEndHasNoNewAttemptBecauseTheNextIntervalTriesAgain(t *testing.T) {
	opts := consentjobs.Args{}.InsertOpts()

	assert.Equal(t, 1, opts.MaxAttempts)
	assert.True(t, opts.UniqueOpts.ByArgs)
	assert.NotContains(t, opts.UniqueOpts.ByState, rivertype.JobStateCompleted)
}

func TestAFailedEndGivesRiverNoTextOfTheError(t *testing.T) {
	e := &ends{done: make(chan struct{}, 1), err: errors.New(`update where consent_id = 'secret'`)}

	err := consentjobs.Worker{
		Ends: e, Notifications: e,
	}.Work(
		t.Context(),
		&river.Job[consentjobs.Args]{JobRow: &rivertype.JobRow{Attempt: 1}},
	)

	require.EqualError(t, err, "the expired flow items failed\nthe withdrawn items failed\n"+
		"the expired consent items failed\nthe noticed collection items failed\nthe notification items failed\n"+
		"the 90-day notification items failed")
	assert.Equal(t, 1, e.consents, "a failed end of the flows does not stop the end of the consents")
	assert.Equal(t, 1, e.withdrawals)
	assert.Equal(t, 1, e.notices)
	assert.Equal(t, 1, e.sends, "a failed end does not stop the notifications")
	assert.Equal(t, 1, e.ninetyDays, "a failed send does not stop the 90-day notifications")
}
