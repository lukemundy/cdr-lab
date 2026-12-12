package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrInvalidArrangement is a notice for an arrangement that the bank cannot end
// (services/datarecipient/design/arrangement-revocation.md, DR-1231).
var ErrInvalidArrangement = errors.New("the bank has no current arrangement with the ID")

type NoticeStore interface {
	// ConsentOfArrangement finds the consent even after its tokens are deleted (DR-1230).
	ConsentOfArrangement(ctx context.Context, bankBrandID, arrangementID string) (string, bool, error)
	// DeleteTokensOfEndedCollections deletes the tokens of each consent with a notice, and returns their count.
	DeleteTokensOfEndedCollections(ctx context.Context) (int, error)
}

// ReceiveNotice records the bank's notice before it returns, and deletes nothing (DR-1232, DR-1242). Only the consent's
// state refuses a notice (DR-1344), so the second of two notices returns ErrInvalidArrangement (DR-1233).
func (e ConsentEnds) ReceiveNotice(ctx context.Context, bankBrandID, arrangementID string) error {
	consentID, ok, err := e.Notices.ConsentOfArrangement(ctx, bankBrandID, arrangementID)
	if err != nil {
		return fmt.Errorf("find the consent of the arrangement: %w", err)
	}

	if !ok {
		return ErrInvalidArrangement
	}

	_, err = ConsentType.ExecuteLatest(ctx, e.Store, consentID, domain.RecordNotice{
		BankBrandID: bankBrandID, At: e.Now(),
	})
	if errors.Is(err, domain.ErrArrangementNotCurrent) {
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
