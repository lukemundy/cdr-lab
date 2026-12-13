package app

import (
	"context"
	"fmt"
	"time"
)

type ConsentStatus string

const (
	StatusWaiting        ConsentStatus = "waiting"
	StatusActive         ConsentStatus = "active"
	StatusNeedsAttention ConsentStatus = "needs_attention"
	StatusEndedByBank    ConsentStatus = "ended_by_bank"
	StatusExpired        ConsentStatus = "expired"
	StatusWithdrawn      ConsentStatus = "withdrawn"
	StatusNotConnected   ConsentStatus = "not_connected"
)

// ConsentRecord has a nil time until its fact occurs.
type ConsentRecord struct {
	ConsentID          string
	BankBrandID        string
	GivenAt            time.Time
	SharingDays        int
	ConsentVersion     int
	TransactionsShared bool
	AuthorisedAt       *time.Time
	ExpiresAt          *time.Time
	NotAuthorisedAt    *time.Time
	ExpiredAt          *time.Time
	WithdrawnAt        *time.Time
	DataDeletedAt      *time.Time
	NeedsAttention     bool
	// CollectionEndedAt is the time the bank's notice was received.
	CollectionEndedAt *time.Time
	// Each successful run collects every data cluster of the consent.
	FirstCollectedAt *time.Time
	LastCollectedAt  *time.Time
	Collections      int
}

// StatusAt returns an expired consent after its sharing period ends, even before the end of consents records it.
func (r ConsentRecord) StatusAt(now time.Time) (ConsentStatus, *time.Time) {
	switch {
	case r.WithdrawnAt != nil:
		return StatusWithdrawn, r.WithdrawnAt
	case r.NotAuthorisedAt != nil:
		return StatusNotConnected, r.NotAuthorisedAt
	case r.ExpiredAt != nil:
		return StatusExpired, r.ExpiredAt
	case r.AuthorisedAt == nil:
		return StatusWaiting, nil
	case !now.Before(*r.ExpiresAt):
		return StatusExpired, r.ExpiresAt
	// A notice also ends a connection that needs attention.
	case r.CollectionEndedAt != nil:
		return StatusEndedByBank, nil
	case r.NeedsAttention:
		return StatusNeedsAttention, nil
	default:
		return StatusActive, nil
	}
}

type ConsentSummary struct {
	ConsentRecord
	Status  ConsentStatus
	EndedAt *time.Time
}

type DashboardUses interface {
	RecordDashboardUse(ctx context.Context, memberID int64, at time.Time) error
}

// DashboardView returns the error from recording the use separately, because the page does not need the record: a lost
// use causes at most one unnecessary 90-day notification.
type DashboardView struct {
	Consents []ConsentSummary
	UseError error
}

// Dashboard records the use only after it reads the consents.
func (c Consents) Dashboard(ctx context.Context, memberID int64) (DashboardView, error) {
	records, err := c.Connections.ConsentRecords(ctx, memberID)
	if err != nil {
		return DashboardView{}, fmt.Errorf("read consents: %w", err)
	}

	now := c.Now()
	view := DashboardView{Consents: make([]ConsentSummary, 0, len(records))}

	for _, r := range records {
		status, endedAt := r.StatusAt(now)
		view.Consents = append(view.Consents, ConsentSummary{ConsentRecord: r, Status: status, EndedAt: endedAt})
	}

	if err := c.DashboardUses.RecordDashboardUse(ctx, memberID, now); err != nil {
		view.UseError = fmt.Errorf("record dashboard use: %w", err)
	}

	return view, nil
}
