package collectionjobs_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/platform/database"
	"github.com/lukemundy/cdr-lab/pkg/platform/database/databasetest"
	"github.com/lukemundy/cdr-lab/pkg/platform/jobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/adapter/collectionjobs"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/migrations"
)

const consentID = "0f7d3c1e-5b2a-4c8d-9e6f-1a2b3c4d5e6f"

type runs struct {
	requests []app.CollectionRequest
	result   app.CollectionResult
	err      error
}

func (r *runs) Run(_ context.Context, req app.CollectionRequest) (app.CollectionResult, error) {
	r.requests = append(r.requests, req)

	return r.result, r.err
}

// Verifies: DR-1008, DR-1023
func TestARunHasNoRetryAndAConnectionHasOneRunAtATime(t *testing.T) {
	opts := collectionjobs.Args{}.InsertOpts()

	assert.Equal(t, 1, opts.MaxAttempts)
	assert.NotContains(t, opts.UniqueOpts.ByState, rivertype.JobStateCompleted)

	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	client, err := jobs.NewInsertOnlyClient(pool)
	require.NoError(t, err)

	customer := &cdrclient.CustomerPresent{IPAddress: "192.0.2.10", UserAgent: "Firefox/146.0"}
	inserter := collectionjobs.Inserter{Client: client}

	for range 2 {
		require.NoError(t, pgx.BeginFunc(t.Context(), pool, func(tx pgx.Tx) error {
			return inserter.InsertFirstRunTx(t.Context(), tx, consentID, customer)
		}))
	}

	_, err = client.Insert(t.Context(), collectionjobs.Args{ConsentID: consentID, Trigger: domain.TriggerMember}, nil)
	require.NoError(t, err)

	rows, err := pool.Query(t.Context(), "SELECT args::text FROM river_job WHERE kind = 'collection_run'")
	require.NoError(t, err)
	args, err := pgx.CollectRows(rows, pgx.RowTo[string])
	require.NoError(t, err)
	require.Len(t, args, 1, "a second run of the connection is the same job")
	assert.JSONEq(t, `{"consentId": "`+consentID+`", "trigger": "first", "customer": {
		"IPAddress": "192.0.2.10", "UserAgent": "Firefox/146.0", "Accept": "", "AcceptLanguage": ""}}`, args[0])
}

// Verifies: DR-0020
func TestTheSpanOfARunHasItsTriggerItsOutcomeAndItsReason(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	ctx, span := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)).Tracer("test").Start(t.Context(), "job")

	r := &runs{result: app.CollectionResult{Outcome: app.CollectionFailed, Failure: domain.ArrangementEnded}}
	err := collectionjobs.Worker{Runs: r}.Work(ctx, &river.Job[collectionjobs.Args]{
		JobRow: &rivertype.JobRow{Attempt: 1}, Args: collectionjobs.Args{ConsentID: consentID, Trigger: "scheduled"},
	})

	span.End()

	require.NoError(t, err)
	assert.Equal(t, []app.CollectionRequest{{ConsentID: consentID, Trigger: domain.TriggerScheduled}}, r.requests)

	attrs := map[attribute.Key]string{}
	for _, a := range spans.Ended()[0].Attributes() {
		attrs[a.Key] = a.Value.AsString()
		assert.NotContains(t, a.Value.String(), consentID)
	}

	assert.Equal(t, map[attribute.Key]string{
		"app.collection.trigger": "scheduled", "app.collection.outcome": "failed",
		"app.collection.failure_reason": "arrangement_ended",
	}, attrs)
}

func TestARunWithNoOutcomeGivesRiverNoTextOfTheError(t *testing.T) {
	r := &runs{err: errors.New(`select where consent_id = '` + consentID + `'`)}

	err := collectionjobs.Worker{Runs: r}.Work(t.Context(), &river.Job[collectionjobs.Args]{
		JobRow: &rivertype.JobRow{Attempt: 1}, Args: collectionjobs.Args{ConsentID: consentID},
	})

	require.EqualError(t, err, "the collection run recorded no outcome")
}

// Verifies: DR-1008
func TestAStartGivesFalseWhenTheConnectionHasARunThatHasNotEnded(t *testing.T) {
	pool := databasetest.New(t)
	require.NoError(t, database.Migrate(t.Context(), pool, migrations.FS))

	client, err := jobs.NewInsertOnlyClient(pool)
	require.NoError(t, err)

	inserter := collectionjobs.Inserter{Client: client}
	req := app.CollectionRequest{ConsentID: consentID, Trigger: domain.TriggerMember}

	started, err := inserter.StartRun(t.Context(), req)
	require.NoError(t, err)
	assert.True(t, started)

	started, err = inserter.StartRun(t.Context(), app.CollectionRequest{
		ConsentID: consentID, Trigger: domain.TriggerScheduled,
	})
	require.NoError(t, err)
	assert.False(t, started)
}

type schedule struct {
	started int
	err     error
}

func (s schedule) StartDue(context.Context) (int, error) { return s.started, s.err }

// Verifies: DR-1000
func TestTheScheduleRunsEach5MinutesWithNoRetry(t *testing.T) {
	assert.Equal(t, 5*time.Minute, collectionjobs.ScheduleInterval)

	opts := collectionjobs.ScheduleArgs{}.InsertOpts()
	assert.Equal(t, 1, opts.MaxAttempts)
	assert.NotContains(t, opts.UniqueOpts.ByState, rivertype.JobStateCompleted)

	job := &river.Job[collectionjobs.ScheduleArgs]{JobRow: &rivertype.JobRow{Attempt: 1}}
	require.NoError(t, collectionjobs.ScheduleWorker{Schedule: schedule{started: 2}}.Work(t.Context(), job))

	err := collectionjobs.ScheduleWorker{
		Schedule: schedule{err: errors.New(`insert where consent_id = '` + consentID + `'`)},
	}.Work(t.Context(), job)
	require.EqualError(t, err, "the scheduled runs did not start")
}
