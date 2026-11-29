package domain

import (
	"crypto/sha256"
	"encoding/binary"
	"time"
)

const (
	// lowTrafficEnd is the end of the low traffic period, which starts at midnight
	// (services/datarecipient/design/data-collection.md, DR-1000).
	lowTrafficEnd = 6 * time.Hour
	// MemberRunInterval is the shortest time between two runs that the member is present for (DR-1005).
	MemberRunInterval = 15 * time.Minute
)

// ScheduledOffset is the time of the scheduled run of a connection after midnight. The hash of the random consent ID
// gives a random time that does not change (DR-1001).
func ScheduledOffset(consentID string) time.Duration {
	sum := sha256.Sum256([]byte(consentID))
	seconds := binary.BigEndian.Uint64(sum[:8]) % uint64(lowTrafficEnd/time.Second)

	return time.Duration(seconds) * time.Second
}

// ScheduledRunDue is true for a current connection from the time of its run of the day until the end of the low
// traffic period, when the connection has no scheduled run that day. lastScheduled is zero before the first scheduled
// run. The day and the time of day are those of a clock on the wall in Australia/Sydney, also on a day with a change
// of daylight saving time.
func ScheduledRunDue(consentID string, lastScheduled, now time.Time) bool {
	local := now.In(sydney)
	year, month, day := local.Date()
	offset := ScheduledOffset(consentID)
	scheduled := time.Date(year, month, day, 0, 0, int(offset/time.Second), 0, sydney)
	end := time.Date(year, month, day, int(lowTrafficEnd/time.Hour), 0, 0, 0, sydney)

	if now.Before(scheduled) || !now.Before(end) {
		return false
	}

	if lastScheduled.IsZero() {
		return true
	}

	lastYear, lastMonth, lastDay := lastScheduled.In(sydney).Date()

	return lastYear != year || lastMonth != month || lastDay != day
}

// MemberRunAvailableAt is the time from which the member can start a run (DR-1005).
func (s ConsentState) MemberRunAvailableAt() time.Time {
	if s.Collection.LastAttendedStarted.IsZero() {
		return time.Time{}
	}

	return s.Collection.LastAttendedStarted.Add(MemberRunInterval)
}
