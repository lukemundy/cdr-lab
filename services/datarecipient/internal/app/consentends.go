package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type OpenFlow struct {
	ConsentID string
	StartedAt time.Time
}

type ConsentEndStore interface {
	OpenFlowsStartedBefore(ctx context.Context, before time.Time) ([]OpenFlow, error)
	// ConsentsToEnd gives the authorised consents whose sharing period ended by the time, with data not deleted.
	ConsentsToEnd(ctx context.Context, at time.Time) ([]string, error)
	// DeleteConnectionData deletes the collected data and the tokens of the consent.
	DeleteConnectionData(ctx context.Context, consentID string) error
}

// ConsentEnds ends each flow with no authorisation after FlowLifetime, and each consent at the end of its sharing
// period (services/datarecipient/design/consent.md, DR-0834 to DR-0837).
type ConsentEnds struct {
	Store eventsourcing.Store
	Ends  ConsentEndStore
	Flows FlowStore
	Now   func() time.Time
}

// ExpireFlows also ends the open flow of a consent that has an outcome, so that no flow keeps its secrets.
func (e ConsentEnds) ExpireFlows(ctx context.Context) (int, error) {
	now := e.Now()

	flows, err := e.Ends.OpenFlowsStartedBefore(ctx, now.Add(-FlowLifetime))
	if err != nil {
		return 0, fmt.Errorf("read the open flows: %w", err)
	}

	var errs []error

	for _, flow := range flows {
		err := ConsentType.Execute(ctx, e.Store, flow.ConsentID, domain.RefuseAuthorisation{
			ErrorCode: domain.FlowExpired, EndedAt: flow.StartedAt.Add(FlowLifetime),
		})
		if err != nil && !errors.Is(err, domain.ErrFlowEnded) {
			errs = append(errs, fmt.Errorf("record the expiry of the flow: %w", err))
			continue
		}

		if _, err := e.Flows.EndFlow(ctx, flow.ConsentID, now); err != nil {
			errs = append(errs, fmt.Errorf("end the flow: %w", err))
		}
	}

	return len(flows), errors.Join(errs...)
}

// ExpireConsents does not revoke the arrangement at the bank, because the bank ends it at the same time (DR-0836).
func (e ConsentEnds) ExpireConsents(ctx context.Context) (int, error) {
	now := e.Now()

	consents, err := e.Ends.ConsentsToEnd(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("read the consents to end: %w", err)
	}

	var errs []error

	for _, consentID := range consents {
		if err := e.end(ctx, consentID, now); err != nil {
			errs = append(errs, err)
		}
	}

	return len(consents), errors.Join(errs...)
}

// end can run again after a failure: it records only the facts that the stream does not have.
func (e ConsentEnds) end(ctx context.Context, consentID string, now time.Time) error {
	state, _, err := ConsentType.Load(ctx, e.Store, consentID)
	if err != nil {
		return fmt.Errorf("load the consent: %w", err)
	}

	if !state.Expired {
		if err := ConsentType.Execute(ctx, e.Store, consentID, domain.ExpireConsent{At: now}); err != nil {
			return fmt.Errorf("record the end of the consent: %w", err)
		}
	}

	if err := e.Ends.DeleteConnectionData(ctx, consentID); err != nil {
		return fmt.Errorf("delete the collected data and the tokens: %w", err)
	}

	if err := ConsentType.Execute(ctx, e.Store, consentID, domain.RecordDataDeletion{}); err != nil {
		return fmt.Errorf("record the deletion: %w", err)
	}

	return nil
}
