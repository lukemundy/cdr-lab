// Package consentjobs ends the authorisation flows and the consents that expired, the arrangements of the withdrawn
// consents, and the tokens of the collections that a bank ended, and sends the notifications that did not go, as a
// periodic River job.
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

// Interval ends a flow within 35 minutes of its consent, and a consent or the tokens after a notice within 1 hour of
// its end (services/datarecipient/design/consent.md, DR-0835, DR-0837, DR-0922 and DR-1246). It also sends a
// notification that did not go and a 90-day notification within 5 minutes (notifications.md, DR-1281 and
// DR-1287).
const Interval = 5 * time.Minute

type Ends interface {
	ExpireFlows(ctx context.Context) (int, error)
	ExpireConsents(ctx context.Context) (int, error)
	EndWithdrawals(ctx context.Context) (int, error)
	EndNoticedCollections(ctx context.Context) (int, error)
}

type Notifications interface {
	SendAllDue(ctx context.Context) (int, error)
	SendNinetyDay(ctx context.Context) (int, error)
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

	Ends          Ends
	Notifications Notifications
}

// Work ends the consents also when the end of the flows fails. It ends the withdrawals before the expired consents,
// so that the end of the sharing period does not end a replaced connection. It sends the notifications last, so that
// a replacement that this run records gets its receipt in the same run.
func (w Worker) Work(ctx context.Context, _ *river.Job[Args]) error {
	return errors.Join(
		end(ctx, "flow", "expired flow", w.Ends.ExpireFlows),
		end(ctx, "withdrawn", "withdrawn", w.Ends.EndWithdrawals),
		end(ctx, "consent", "expired consent", w.Ends.ExpireConsents),
		end(ctx, "notice", "noticed collection", w.Ends.EndNoticedCollections),
		end(ctx, "notification", "notification", w.Notifications.SendAllDue),
		end(ctx, "ninety_day", "90-day notification", w.Notifications.SendNinetyDay),
	)
}

// end gives the attribute app.<kind>.count with the number of items that it found.
func end(ctx context.Context, kind, items string, endItems func(context.Context) (int, error)) error {
	count, err := endItems(ctx)
	trace.SpanFromContext(ctx).SetAttributes(attribute.Int("app."+kind+".count", count))

	if err != nil {
		// River keeps the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the items failed", "app.end.kind", kind, "error.type", fmt.Sprintf("%T", err))

		return fmt.Errorf("the %s items failed", items)
	}

	return nil
}
