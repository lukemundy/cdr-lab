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

type RevocationOutcome string

const (
	// RevocationNone is a withdrawal of a consent with no arrangement.
	RevocationNone     RevocationOutcome = ""
	RevocationAccepted RevocationOutcome = "accepted"
	RevocationFailed   RevocationOutcome = "failed"
)

type WithdrawalResult struct {
	Revocation RevocationOutcome
	// EndError is a failure after the record of the withdrawal, which the end of consents tries again (DR-0922).
	EndError error
	// ReceiptError is a CDR receipt that did not go, which the job sends later (DR-1286, DR-1287).
	ReceiptError error
}

// Withdraw gives domain.ErrConsentNotFound for a consent of a different member, domain.ErrConsentEnded for a
// consent that ended or whose callback is in progress, and no error after the record of the withdrawal (DR-1200).
func (e ConsentEnds) Withdraw(ctx context.Context, memberID int64, consentID string) (WithdrawalResult, error) {
	state, _, err := ConsentType.Load(ctx, e.Store, consentID)
	if err != nil {
		return WithdrawalResult{}, fmt.Errorf("load the consent: %w", err)
	}

	if !state.Given || state.MemberID != memberID {
		return WithdrawalResult{}, domain.ErrConsentNotFound
	}

	now := e.Now()

	// The end of the flow refuses its callback. A flow that ended before is a callback in progress (DR-1201).
	if state.Outcome == domain.ConsentPending && !state.Withdrawn {
		ended, err := e.Flows.EndFlow(ctx, consentID, now)
		if err != nil {
			return WithdrawalResult{}, fmt.Errorf("end the flow: %w", err)
		}

		if !ended {
			return WithdrawalResult{}, domain.ErrConsentEnded
		}
	}

	return e.withdraw(ctx, consentID, domain.WithdrawConsent{Method: domain.WithdrawnOnDashboard, At: now})
}

// WithdrawReplaced gives each failure in EndError, because the end of consents records the withdrawal again.
func (e ConsentEnds) WithdrawReplaced(
	ctx context.Context, consentID, replacedBy string, at time.Time,
) WithdrawalResult {
	result, err := e.withdraw(ctx, consentID, domain.WithdrawConsent{
		Method: domain.WithdrawnByReplacement, ReplacedBy: replacedBy, At: at,
	})
	if err != nil {
		return WithdrawalResult{EndError: err}
	}

	return result
}

// withdraw records the withdrawal, and ends the arrangement of an authorised consent in the same request (DR-1198).
// A second request that records first gives domain.ErrConsentEnded.
func (e ConsentEnds) withdraw(
	ctx context.Context, consentID string, withdrawal domain.WithdrawConsent,
) (WithdrawalResult, error) {
	state, version, err := ConsentType.Load(ctx, e.Store, consentID)
	if err != nil {
		return WithdrawalResult{}, fmt.Errorf("load the consent: %w", err)
	}

	err = ConsentType.ExecuteAt(ctx, e.Store, consentID, version, withdrawal)
	if errors.Is(err, eventsourcing.ErrVersionConflict) {
		return WithdrawalResult{}, domain.ErrConsentEnded
	}

	if err != nil {
		return WithdrawalResult{}, fmt.Errorf("record the withdrawal: %w", err)
	}

	if state.Outcome != domain.ConsentAuthorised {
		return WithdrawalResult{}, nil
	}

	var result WithdrawalResult

	// After a notice, the bank has no arrangement to end (DR-1245, DR-1247).
	if state.CollectionEnded {
		result.EndError = e.deleteData(ctx, consentID)
	} else {
		result.Revocation, result.EndError = e.endArrangement(ctx, consentID, state, withdrawal.At)
	}

	// The receipt goes after the end of the arrangement, so that a slow mail server does not delay the end
	// (DR-1263, DR-1286).
	result.ReceiptError = e.Receipts.SendDue(ctx, consentID)

	return result, nil
}

// EndWithdrawals gives the number of withdrawals that it found. It can run again after a failure: it records only
// the facts that the stream does not have.
func (e ConsentEnds) EndWithdrawals(ctx context.Context) (int, error) {
	withdrawals, err := e.Ends.Withdrawals(ctx)
	if err != nil {
		return 0, fmt.Errorf("read the withdrawals: %w", err)
	}

	var errs []error

	for _, w := range withdrawals {
		if err := e.endWithdrawal(ctx, w); err != nil {
			errs = append(errs, err)
		}
	}

	return len(withdrawals), errors.Join(errs...)
}

func (e ConsentEnds) endWithdrawal(ctx context.Context, w Withdrawal) error {
	state, _, err := ConsentType.Load(ctx, e.Store, w.ConsentID)
	if err != nil {
		return fmt.Errorf("load the consent: %w", err)
	}

	if !state.Withdrawn {
		err := ConsentType.Execute(ctx, e.Store, w.ConsentID, domain.WithdrawConsent{
			Method: domain.WithdrawnByReplacement, ReplacedBy: w.ReplacedBy, At: w.WithdrawnAt,
		})
		if err != nil {
			return fmt.Errorf("record the replacement: %w", err)
		}
	}

	if state.CollectionEnded {
		return e.deleteData(ctx, w.ConsentID)
	}

	_, err = e.endArrangement(ctx, w.ConsentID, state, w.WithdrawnAt)

	return err
}

// endArrangement revokes the arrangement and then deletes the data and the tokens. A failed revocation keeps them
// until RevocationRetry after the withdrawal, and then they are deleted with no revocation (DR-0922).
func (e ConsentEnds) endArrangement(
	ctx context.Context, consentID string, state domain.ConsentState, withdrawnAt time.Time,
) (RevocationOutcome, error) {
	revokeErr := e.revoke(ctx, state)
	if revokeErr != nil && e.Now().Before(withdrawnAt.Add(RevocationRetry)) {
		return RevocationFailed, fmt.Errorf("revoke the arrangement: %w", revokeErr)
	}

	outcome := RevocationAccepted
	if revokeErr != nil {
		outcome = RevocationFailed
	}

	if err := e.deleteData(ctx, consentID); err != nil {
		return outcome, err
	}

	if revokeErr != nil {
		return outcome, fmt.Errorf("delete the data with no revocation after %s: %w", RevocationRetry, revokeErr)
	}

	return outcome, nil
}

func (e ConsentEnds) deleteData(ctx context.Context, consentID string) error {
	if err := e.Ends.DeleteConnectionData(ctx, consentID); err != nil {
		return fmt.Errorf("delete the collected data and the tokens: %w", err)
	}

	if err := ConsentType.Execute(ctx, e.Store, consentID, domain.RecordDataDeletion{}); err != nil {
		return fmt.Errorf("record the deletion: %w", err)
	}

	return nil
}

// revoke gives nil for a 422, because the bank has no arrangement to end (DR-1198).
func (e ConsentEnds) revoke(ctx context.Context, state domain.ConsentState) error {
	bank, ok := e.Banks.Bank(state.Choices.BankBrandID)
	if !ok {
		return ErrBankNotOffered
	}

	clientID, err := e.Registrations.Ensure(ctx, bank)
	if err != nil {
		return fmt.Errorf("get the registration: %w", err)
	}

	err = e.CDR.RevokeArrangement(ctx, cdrclient.Revocation{
		Issuer: bank.Issuer, ClientID: clientID, CDRArrangementID: state.CDRArrangementID,
	})
	if errors.Is(err, cdrclient.ErrArrangementNotValid) {
		return nil
	}

	return err
}
