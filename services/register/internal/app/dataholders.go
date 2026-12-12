package app

import (
	"context"
	"time"

	"github.com/lukemundy/cdr-lab/services/register/internal/domain"
)

type DataHolderBrandItem struct {
	Brand domain.DataHolderBrand
	// LastUpdated is the time of the last event of the brand's data holder.
	LastUpdated time.Time
}

type DataHolderLegalEntity struct {
	LegalEntityID   string                  `json:"legalEntityId"`
	LegalEntityName string                  `json:"legalEntityName"`
	LogoURI         string                  `json:"logoUri"`
	Status          domain.DataHolderStatus `json:"status"`
}

type RegisteredDataHolderBrandItem struct {
	Brand       domain.DataHolderBrand
	LegalEntity DataHolderLegalEntity
	// LastUpdated is the time of the last event of the brand's data holder.
	LastUpdated time.Time
}

type DataHolderBrandQuery struct {
	// Industry is nil for all industries.
	Industry *domain.Industry
	// UpdatedSince is nil for no limit.
	UpdatedSince *time.Time
	// Page starts at 1.
	Page     int
	PageSize int
}

// DataHolderBrandReader returns the brands ordered by ID.
type DataHolderBrandReader interface {
	// DataHolderBrands returns the brands that are not REMOVED with the
	// industry, or with any industry when industry is nil.
	DataHolderBrands(ctx context.Context, industry *domain.Industry) ([]DataHolderBrandItem, error)
}

// RegisteredDataHolderBrandReader returns the brands ordered by ID.
type RegisteredDataHolderBrandReader interface {
	// RegisteredDataHolderBrands returns one page of the brands that have a dataHolderBrandId, in any status, and the
	// total number of brands across all pages.
	RegisteredDataHolderBrands(
		ctx context.Context,
		query DataHolderBrandQuery,
	) (page []RegisteredDataHolderBrandItem, total int, err error)
}

type DataHolderItem struct {
	DataHolder domain.DataHolder
	// LastUpdated is the time of the data holder's last event, which includes changes to its brands.
	LastUpdated time.Time
	// Version is the data holder's stream version.
	Version int64
}

type DataHolderPageQuery struct {
	// Status is nil for all statuses.
	Status *domain.DataHolderStatus
	// NameContains matches part of the legal entity name or of a brand name, ignoring case. It is empty to match every
	// name.
	NameContains string
	Sort         ParticipantSort
	Descending   bool
	// Page starts at 1.
	Page     int
	PageSize int
}

// DataHolderPageReader sorts by legal entity ID after the query's sort, so that each page is stable.
type DataHolderPageReader interface {
	DataHolderPage(ctx context.Context, query DataHolderPageQuery) (page []DataHolderItem, total int, err error)
}

// DataHolderDetailReader returns an error that wraps domain.ErrNotFound when no data holder has the legal entity ID.
type DataHolderDetailReader interface {
	DataHolder(ctx context.Context, legalEntityID string) (DataHolderItem, error)
}
