// Package consentjobs ends the authorisation flows and the consents that expired, as a periodic River job.
package consentjobs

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

// Interval ends a flow within 35 minutes of its consent, and a consent within 1 hour of its end
// (services/datarecipient/design/consent.md, DR-0835 and DR-0837).
const Interval = 5 * time.Minute

type Ends interface {
	ExpireFlows(ctx context.Context) (int, error)
	ExpireConsents(ctx context.Context) (int, error)
}

type Args struct{}

func (Args) Kind() string { return "consent_end" }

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

	Ends Ends
}

// Work ends the consents also when the end of the flows fails.
func (w Worker) Work(ctx context.Context, _ *river.Job[Args]) error {
	return errors.Join(end(ctx, "flow", w.Ends.ExpireFlows), end(ctx, "consent", w.Ends.ExpireConsents))
}

func end(ctx context.Context, kind string, expire func(context.Context) (int, error)) error {
	count, err := expire(ctx)
	trace.SpanFromContext(ctx).SetAttributes(attribute.Int("app."+kind+".expired.count", count))

	if err != nil {
		// River keeps the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the expired items did not end", "app.end.kind", kind,
			"error.type", fmt.Sprintf("%T", err))

		return fmt.Errorf("the expired %s items did not end", kind)
	}

	return nil
}
