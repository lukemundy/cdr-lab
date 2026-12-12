package app

import (
	"context"
	"time"

	"github.com/lukemundy/cdr-lab/services/register/internal/domain"
)

type DataRecipientItem struct {
	DataRecipient domain.DataRecipient
	// LastUpdated is the time of the data recipient's last event, which includes changes to its brands and software
	// products.
	LastUpdated time.Time
	// Version is the data recipient's stream version.
	Version int64
}

// DataRecipientReader returns every data recipient, ordered by legal entity ID.
type DataRecipientReader interface {
	DataRecipients(ctx context.Context) ([]DataRecipientItem, error)
}

type DataRecipientPageQuery struct {
	// Status is nil for all statuses.
	Status *domain.DataRecipientStatus
	// NameContains matches part of the name, ignoring case. It is empty to match every name.
	NameContains string
	Sort         ParticipantSort
	Descending   bool
	// Page starts at 1.
	Page     int
	PageSize int
}

// DataRecipientPageReader sorts by legal entity ID after the query's sort, so that each page is stable.
type DataRecipientPageReader interface {
	DataRecipientPage(
		ctx context.Context,
		query DataRecipientPageQuery,
	) (page []DataRecipientItem, total int, err error)
}

// DataRecipientDetailReader returns an error that wraps domain.ErrNotFound when no data recipient has the legal entity
// ID.
type DataRecipientDetailReader interface {
	DataRecipient(ctx context.Context, legalEntityID string) (DataRecipientItem, error)
}
