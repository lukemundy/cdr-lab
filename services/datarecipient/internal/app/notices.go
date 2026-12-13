package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// ErrInvalidArrangement is a notice for an arrangement that the bank cannot end.
var ErrInvalidArrangement = errors.New("bank has no current arrangement with this ID")

type NoticeStore interface {
	// ConsentOfArrangement finds the consent even after its tokens are deleted.
	ConsentOfArrangement(ctx context.Context, bankBrandID, arrangementID string) (string, bool, error)
	// DeleteTokensOfEndedCollections returns the number of consents.
	DeleteTokensOfEndedCollections(ctx context.Context) (int, error)
}

// ReceiveNotice records the bank's notice before it returns, and deletes nothing. Only the consent's state refuses a
// notice, so the second of two notices returns ErrInvalidArrangement.
func (e ConsentEnds) ReceiveNotice(ctx context.Context, bankBrandID, arrangementID string) error {
	consentID, ok, err := e.Notices.ConsentOfArrangement(ctx, bankBrandID, arrangementID)
	if err != nil {
		return fmt.Errorf("find consent for arrangement: %w", err)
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
		return fmt.Errorf("record notice: %w", err)
	}

	return nil
}

// EndNoticedCollections keeps the collected data.
func (e ConsentEnds) EndNoticedCollections(ctx context.Context) (int, error) {
	count, err := e.Notices.DeleteTokensOfEndedCollections(ctx)
	if err != nil {
		return count, fmt.Errorf("delete tokens of ended collections: %w", err)
	}

	return count, nil
}
