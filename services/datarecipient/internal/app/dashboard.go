package app

import (
	"context"
	"fmt"
	"time"
)

// ConsentStatus is the state of a consent on the consumer dashboard
// (services/datarecipient/design/consumer-dashboard.md, DR-1162 to DR-1167 and DR-1254).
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

// ConsentRecord has a nil time until its fact.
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
	// CollectionEndedAt is the time of the receipt of the notice of the bank (DR-1255).
	CollectionEndedAt *time.Time
	// The successful collection runs. Each run gets each data cluster of the consent (DR-1173).
	FirstCollectedAt *time.Time
	LastCollectedAt  *time.Time
	Collections      int
}

// StatusAt gives an expired consent after the end of its sharing period, also before the end of consents records it
// (DR-1160).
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
	// A notice also ends a connection that needs attention (DR-1259).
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

// DashboardUses keeps the last use of the dashboard by each member, for the 90-day notifications
// (services/datarecipient/design/notifications.md, DR-1278).
type DashboardUses interface {
	RecordDashboardUse(ctx context.Context, memberID int64, at time.Time) error
}

// DashboardView has the error of the record of the use apart, because the page does not need the record: a lost
// use gives at most one 90-day notification that is not necessary.
type DashboardView struct {
	Consents []ConsentSummary
	UseError error
}

// Dashboard records the time as the last use of the dashboard by the member after it reads the consents (DR-1278).
func (c Consents) Dashboard(ctx context.Context, memberID int64) (DashboardView, error) {
	records, err := c.Connections.ConsentRecords(ctx, memberID)
	if err != nil {
		return DashboardView{}, fmt.Errorf("read the consents: %w", err)
	}

	now := c.Now()
	view := DashboardView{Consents: make([]ConsentSummary, 0, len(records))}

	for _, r := range records {
		status, endedAt := r.StatusAt(now)
		view.Consents = append(view.Consents, ConsentSummary{ConsentRecord: r, Status: status, EndedAt: endedAt})
	}

	if err := c.DashboardUses.RecordDashboardUse(ctx, memberID, now); err != nil {
		view.UseError = fmt.Errorf("record the use of the dashboard: %w", err)
	}

	return view, nil
}
