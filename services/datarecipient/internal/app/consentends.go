package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// RevocationRetry is how long after a withdrawal a failed revocation keeps the consent's data.
const RevocationRetry = time.Hour

type OpenFlow struct {
	ConsentID string
	StartedAt time.Time
}

// Withdrawal is a withdrawn consent with an arrangement to end, or a replaced connection whose withdrawal is not
// recorded, which has ReplacedBy.
type Withdrawal struct {
	ConsentID   string
	WithdrawnAt time.Time
	ReplacedBy  string
}

type ArrangementRevoker interface {
	RevokeArrangement(ctx context.Context, revocation cdrclient.Revocation) error
}

type ConsentEndStore interface {
	OpenFlowsStartedBefore(ctx context.Context, before time.Time) ([]OpenFlow, error)
	// ConsentsToEnd returns only consents whose data is not yet deleted.
	ConsentsToEnd(ctx context.Context, at time.Time) ([]string, error)
	Withdrawals(ctx context.Context) ([]Withdrawal, error)
	// DeleteConnectionData also deletes the tokens.
	DeleteConnectionData(ctx context.Context, consentID string) error
}

type ConsentEnds struct {
	Store         eventsourcing.Store
	Ends          ConsentEndStore
	Flows         FlowStore
	Banks         OfferedBanks
	Registrations BankRegistration
	CDR           ArrangementRevoker
	Notices       NoticeStore
	Receipts      Receipts
	Now           func() time.Time
}

// ExpireFlows also ends the open flow of a consent that has an outcome, so that no flow keeps its secrets.
func (e ConsentEnds) ExpireFlows(ctx context.Context) (int, error) {
	now := e.Now()

	flows, err := e.Ends.OpenFlowsStartedBefore(ctx, now.Add(-FlowLifetime))
	if err != nil {
		return 0, fmt.Errorf("read open flows: %w", err)
	}

	var errs []error

	for _, flow := range flows {
		err := ConsentType.Execute(ctx, e.Store, flow.ConsentID, domain.RefuseAuthorisation{
			ErrorCode: domain.FlowExpired, EndedAt: flow.StartedAt.Add(FlowLifetime),
		})
		if err != nil && !errors.Is(err, domain.ErrFlowEnded) {
			errs = append(errs, fmt.Errorf("record flow expiry: %w", err))
			continue
		}

		if _, err := e.Flows.EndFlow(ctx, flow.ConsentID, now); err != nil {
			errs = append(errs, fmt.Errorf("end flow: %w", err))
		}
	}

	return len(flows), errors.Join(errs...)
}

// ExpireConsents does not revoke the arrangement at the bank, because the bank ends it at the same time.
func (e ConsentEnds) ExpireConsents(ctx context.Context) (int, error) {
	now := e.Now()

	consents, err := e.Ends.ConsentsToEnd(ctx, now)
	if err != nil {
		return 0, fmt.Errorf("read consents to end: %w", err)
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
		return fmt.Errorf("load consent: %w", err)
	}

	if !state.Expired {
		if err := ConsentType.Execute(ctx, e.Store, consentID, domain.ExpireConsent{At: now}); err != nil {
			return fmt.Errorf("record consent end: %w", err)
		}
	}

	if err := e.Ends.DeleteConnectionData(ctx, consentID); err != nil {
		return fmt.Errorf("delete collected data and tokens: %w", err)
	}

	if err := ConsentType.Execute(ctx, e.Store, consentID, domain.RecordDataDeletion{}); err != nil {
		return fmt.Errorf("record deletion: %w", err)
	}

	return nil
}
