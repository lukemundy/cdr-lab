package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrNeedsAttention is a request for a run of a connection that needs attention (DR-1021).
var ErrNeedsAttention = errors.New("the connection needs attention")

// ScheduledConnection is a current connection that does not need attention. LastScheduledAt is nil before its first
// scheduled run.
type ScheduledConnection struct {
	ConsentID       string
	LastScheduledAt *time.Time
}

type ScheduleStore interface {
	// CurrentConnections gives the connections whose collection consent is current at the time.
	CurrentConnections(ctx context.Context, at time.Time) ([]ScheduledConnection, error)
}

// RunStarter starts a collection run. It gives false when the connection has a run that has not ended (DR-1008).
type RunStarter interface {
	StartRun(ctx context.Context, req CollectionRequest) (bool, error)
}

// CollectionSchedule starts the scheduled run of each connection (services/datarecipient/design/data-collection.md,
// DR-1000 to DR-1002).
type CollectionSchedule struct {
	Connections ScheduleStore
	Runs        RunStarter
	Now         func() time.Time
}

// StartDue gives the number of runs that it started.
func (s CollectionSchedule) StartDue(ctx context.Context) (int, error) {
	now := s.Now()

	connections, err := s.Connections.CurrentConnections(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("read the connections: %w", err)
	}

	var (
		started int
		errs    []error
	)

	for _, c := range connections {
		var last time.Time
		if c.LastScheduledAt != nil {
			last = *c.LastScheduledAt
		}

		if !domain.ScheduledRunDue(c.ConsentID, last, now) {
			continue
		}

		ok, err := s.Runs.StartRun(ctx, CollectionRequest{ConsentID: c.ConsentID, Trigger: domain.TriggerScheduled})
		if err != nil {
			errs = append(errs, fmt.Errorf("start the run: %w", err))
			continue
		}

		if ok {
			started++
		}
	}

	return started, errors.Join(errs...)
}

// MemberRun is the answer to a request of the member for new data. AvailableAt is the time from which the member can
// start a run when the request started none (DR-1005), and zero when a run is in progress.
type MemberRun struct {
	Started     bool
	AvailableAt time.Time
}

// RequestRun starts a run that the member is present for (DR-1004 to DR-1006). It gives domain.ErrConsentNotFound for
// a consent that is not a current connection of the member, and ErrNeedsAttention.
func (c Consents) RequestRun(
	ctx context.Context, memberID int64, consentID string, customer cdrclient.CustomerPresent, full bool,
) (MemberRun, error) {
	state, _, err := ConsentType.Load(ctx, c.Store, consentID)
	if err != nil {
		return MemberRun{}, fmt.Errorf("load the consent: %w", err)
	}

	now := c.Now()

	// A consent is not current from its expiry time, also before the end of consents records the expiry (DR-1249).
	if state.MemberID != memberID || state.Outcome != domain.ConsentAuthorised || state.Expired ||
		!now.Before(state.ExpiresAt) {
		return MemberRun{}, domain.ErrConsentNotFound
	}

	// After a notice, the connection has no action to get new data, as for a connection that needs attention.
	if state.Collection.NeedsAttention || state.CollectionEnded {
		return MemberRun{}, ErrNeedsAttention
	}

	if available := state.MemberRunAvailableAt(); now.Before(available) {
		return MemberRun{AvailableAt: available}, nil
	}

	// The insert does not stop when the browser cancels the request, so that the member sees the run that started.
	started, err := c.Runs.StartRun(context.WithoutCancel(ctx), CollectionRequest{
		ConsentID: consentID, Trigger: domain.TriggerMember, Full: full, Customer: &customer,
	})
	if err != nil {
		return MemberRun{}, fmt.Errorf("start the run: %w", err)
	}

	return MemberRun{Started: started}, nil
}
