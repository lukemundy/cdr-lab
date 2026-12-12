package collectionjobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// ScheduleInterval starts a scheduled run within 5 minutes of its due time.
const ScheduleInterval = 5 * time.Minute

type Schedule interface {
	StartDue(ctx context.Context) (int, error)
}

type ScheduleArgs struct{}

func (ScheduleArgs) Kind() string { return "collection_schedule" }

// InsertOpts sets no retry and no unique completed state, so that the next interval runs the job again.
func (ScheduleArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}}}
}

func SchedulePeriodicJob(interval time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(interval),
		func() (river.JobArgs, *river.InsertOpts) { return ScheduleArgs{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}

type ScheduleWorker struct {
	river.WorkerDefaults[ScheduleArgs]

	Schedule Schedule
}

func (w ScheduleWorker) Work(ctx context.Context, _ *river.Job[ScheduleArgs]) error {
	started, err := w.Schedule.StartDue(ctx)
	trace.SpanFromContext(ctx).SetAttributes(attribute.Int("app.collection.started.count", started))

	if err != nil {
		// River stores the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the scheduled runs did not start", "error.type", fmt.Sprintf("%T", err))

		return errors.New("the scheduled runs did not start")
	}

	return nil
}
