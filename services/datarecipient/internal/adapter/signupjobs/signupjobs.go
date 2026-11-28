// Package signupjobs deletes the pending sign-ups that ended, as a periodic River job.
package signupjobs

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

// Interval is much shorter than the 24 hours in which a pending sign-up that ended must be deleted.
const Interval = time.Hour

type Deleter interface {
	DeleteEndedSignUps(ctx context.Context) (int64, error)
}

type Args struct{}

func (Args) Kind() string { return "ended_sign_up_deletion" }

// InsertOpts has no retry and no unique completed state, so that the next interval runs the job again.
func (Args) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}}}
}

func PeriodicJob(interval time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(interval),
		func() (river.JobArgs, *river.InsertOpts) { return Args{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}

type Worker struct {
	river.WorkerDefaults[Args]

	SignUps Deleter
}

func (w Worker) Work(ctx context.Context, _ *river.Job[Args]) error {
	deleted, err := w.SignUps.DeleteEndedSignUps(ctx)
	if err != nil {
		// River keeps the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the ended sign-ups were not deleted", "error.type", fmt.Sprintf("%T", err))

		return errors.New("the ended sign-ups were not deleted")
	}

	trace.SpanFromContext(ctx).SetAttributes(attribute.Int64("app.sign_up.deleted.count", deleted))

	return nil
}
