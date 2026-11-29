package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrInvalidArrangement is a notice for an arrangement that the bank cannot end
// (services/datarecipient/design/arrangement-revocation.md, DR-1231).
var ErrInvalidArrangement = errors.New("the bank has no current arrangement with the ID")

type NoticeStore interface {
	// ConsentOfArrangement finds the consent also after the deletion of its tokens (DR-1230).
	ConsentOfArrangement(ctx context.Context, bankBrandID, arrangementID string) (string, bool, error)
	// DeleteTokensOfEndedCollections deletes the tokens of each consent with a notice, and gives their number.
	DeleteTokensOfEndedCollections(ctx context.Context) (int, error)
}

// ReceiveNotice records the notice of the bank before it returns, and deletes nothing (DR-1232, DR-1242). A notice
// at the same time as a different append gives ErrInvalidArrangement, so that one of two notices records (DR-1233).
func (e ConsentEnds) ReceiveNotice(ctx context.Context, bankBrandID, arrangementID string) error {
	consentID, ok, err := e.Notices.ConsentOfArrangement(ctx, bankBrandID, arrangementID)
	if err != nil {
		return fmt.Errorf("find the consent of the arrangement: %w", err)
	}

	if !ok {
		return ErrInvalidArrangement
	}

	_, version, err := ConsentType.Load(ctx, e.Store, consentID)
	if err != nil {
		return fmt.Errorf("load the consent: %w", err)
	}

	err = ConsentType.ExecuteAt(ctx, e.Store, consentID, version, domain.RecordNotice{
		BankBrandID: bankBrandID, At: e.Now(),
	})
	if errors.Is(err, domain.ErrArrangementNotCurrent) || errors.Is(err, eventsourcing.ErrVersionConflict) {
		return ErrInvalidArrangement
	}

	if err != nil {
		return fmt.Errorf("record the notice: %w", err)
	}

	return nil
}

// EndNoticedCollections deletes the tokens after a notice, and keeps the collected data (DR-1246).
func (e ConsentEnds) EndNoticedCollections(ctx context.Context) (int, error) {
	count, err := e.Notices.DeleteTokensOfEndedCollections(ctx)
	if err != nil {
		return count, fmt.Errorf("delete the tokens of the ended collections: %w", err)
	}

	return count, nil
}
