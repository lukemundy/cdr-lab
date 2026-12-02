// Package collectionjobs runs each collection run of a connection as a River job.
package collectionjobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// Args has the consent ID as the only unique field, so that a connection has one run at a time
// (services/datarecipient/design/data-collection.md, DR-1008).
type Args struct {
	ConsentID string                   `json:"consentId"      river:"unique"`
	Trigger   domain.CollectionTrigger `json:"trigger"`
	Full      bool                     `json:"full,omitempty"`
	// Customer is nil for an unattended run. The job row keeps it, and the telemetry does not.
	Customer *cdrclient.CustomerPresent `json:"customer,omitempty"`
}

func (Args) Kind() string { return "collection_run" }

// InsertOpts has no retry, because a failed run waits for the next run (DR-1023).
func (Args) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByArgs: true, ByState: []rivertype.JobState{
		rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRunning,
		rivertype.JobStateRetryable, rivertype.JobStateScheduled,
	}}}
}

type Inserter struct {
	Client *river.Client[pgx.Tx]
}

func (i Inserter) InsertFirstRunTx(
	ctx context.Context, tx pgx.Tx, consentID string, customer *cdrclient.CustomerPresent,
) error {
	_, err := i.Client.InsertTx(ctx, tx, Args{ConsentID: consentID, Trigger: domain.TriggerFirst, Customer: customer},
		nil)

	return err
}

var _ app.RunStarter = Inserter{}

func (i Inserter) StartRun(ctx context.Context, req app.CollectionRequest) (bool, error) {
	result, err := i.Client.Insert(ctx, Args{
		ConsentID: req.ConsentID, Trigger: req.Trigger, Full: req.Full, Customer: req.Customer,
	}, nil)
	if err != nil {
		return false, err
	}

	return !result.UniqueSkippedAsDuplicate, nil
}

type Runs interface {
	Run(ctx context.Context, req app.CollectionRequest) (app.CollectionResult, error)
}

type Worker struct {
	river.WorkerDefaults[Args]

	Runs Runs
}

// Work gives the span of the job the trigger and the outcome of the run (DR-0020).
func (w Worker) Work(ctx context.Context, job *river.Job[Args]) error {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute.String("app.collection.trigger", string(job.Args.Trigger)))

	result, err := w.Runs.Run(ctx, app.CollectionRequest{
		ConsentID: job.Args.ConsentID, Trigger: job.Args.Trigger, Full: job.Args.Full, Customer: job.Args.Customer,
	})
	if err != nil {
		// River keeps the text in the job and in telemetry, and a database error can contain query arguments.
		slog.ErrorContext(ctx, "the collection run recorded no outcome", "error.type", fmt.Sprintf("%T", err))

		return errors.New("the collection run recorded no outcome")
	}

	span.SetAttributes(attribute.String("app.collection.outcome", string(result.Outcome)))

	if result.Failure != "" {
		span.SetAttributes(attribute.String("app.collection.failure_reason", string(result.Failure)))
	}

	return nil
}
