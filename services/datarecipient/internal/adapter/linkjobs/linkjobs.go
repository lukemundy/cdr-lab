// Package linkjobs deletes the pending sign-ups and the password resets that ended, as a periodic River job.
package linkjobs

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

// Interval is much shorter than the 24 hours in which a pending sign-up or a reset that ended must be deleted.
const Interval = time.Hour

type SignUpDeleter interface {
	DeleteEndedSignUps(ctx context.Context) (int64, error)
}

type ResetDeleter interface {
	DeleteEndedPasswordResets(ctx context.Context) (int64, error)
}

type Args struct{}

func (Args) Kind() string { return "ended_link_deletion" }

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

	SignUps SignUpDeleter
	Resets  ResetDeleter
}

// Work deletes the resets also when the deletion of the sign-ups fails.
func (w Worker) Work(ctx context.Context, _ *river.Job[Args]) error {
	signUpErr := deleteEnded(ctx, "sign_up", w.SignUps.DeleteEndedSignUps)
	resetErr := deleteEnded(ctx, "password_reset", w.Resets.DeleteEndedPasswordResets)

	return errors.Join(signUpErr, resetErr)
}

func deleteEnded(ctx context.Context, kind string, remove func(context.Context) (int64, error)) error {
	deleted, err := remove(ctx)
	if err != nil {
		// River keeps the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the ended links were not deleted", "app.link.kind", kind,
			"error.type", fmt.Sprintf("%T", err))

		return fmt.Errorf("the ended %s links were not deleted", kind)
	}

	trace.SpanFromContext(ctx).SetAttributes(attribute.Int64("app."+kind+".deleted.count", deleted))

	return nil
}
