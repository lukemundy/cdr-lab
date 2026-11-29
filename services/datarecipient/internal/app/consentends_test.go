package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type memoryEnds struct {
	flows       []app.OpenFlow
	toEnd       []string
	withdrawals []app.Withdrawal
	deleted     []string
	deleteOK    bool
}

func (m *memoryEnds) OpenFlowsStartedBefore(_ context.Context, before time.Time) ([]app.OpenFlow, error) {
	var open []app.OpenFlow

	for _, f := range m.flows {
		if f.StartedAt.Before(before) {
			open = append(open, f)
		}
	}

	return open, nil
}

func (m *memoryEnds) ConsentsToEnd(context.Context, time.Time) ([]string, error) { return m.toEnd, nil }

func (m *memoryEnds) Withdrawals(context.Context) ([]app.Withdrawal, error) {
	return m.withdrawals, nil
}

func (m *memoryEnds) DeleteConnectionData(_ context.Context, consentID string) error {
	if !m.deleteOK {
		return errors.New("the database is not available")
	}

	m.deleted = append(m.deleted, consentID)

	return nil
}

func newEnds(c *consentsTest, ends *memoryEnds) app.ConsentEnds {
	return app.ConsentEnds{
		Store: c.events, Ends: ends, Flows: c.flows, Receipts: c.receipts, Now: func() time.Time { return c.now },
	}
}

// Verifies: DR-0837, DR-0840, DR-0830
func TestAFlowWithNoAuthorisationAfter30MinutesEndsWithFlowExpired(t *testing.T) {
	c := newConsentsTest()
	c.start(t)

	ends := &memoryEnds{flows: []app.OpenFlow{{ConsentID: consentID, StartedAt: startTime}}}

	c.now = startTime.Add(29 * time.Minute)
	count, err := newEnds(c, ends).ExpireFlows(t.Context())
	require.NoError(t, err)
	assert.Zero(t, count, "a flow of less than 30 minutes")

	c.now = startTime.Add(34 * time.Minute)
	count, err = newEnds(c, ends).ExpireFlows(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, domain.AuthorisationNotGranted{ErrorCode: "flow_expired", EndedAt: startTime.Add(30 * time.Minute)},
		c.events.events(t)[1])
	assert.Equal(t, c.now, c.flows.ended[consentID])
}

func TestAnOpenFlowOfAConsentWithAnOutcomeEndsWithNoNewEvent(t *testing.T) {
	c := newConsentsTest()
	c.bank.parErr = errors.New("the bank refused the request")
	c.give(t)
	_, err := c.consents.Start(t.Context(), session, consentID)
	require.ErrorIs(t, err, app.ErrBankNotAvailable)

	c.now = startTime.Add(time.Hour)
	_, err = newEnds(c, &memoryEnds{flows: []app.OpenFlow{{ConsentID: consentID, StartedAt: startTime}}}).
		ExpireFlows(t.Context())

	require.NoError(t, err)
	assert.Len(t, c.events.events(t), 2, "the par_failed outcome only")
	assert.Contains(t, c.flows.ended, consentID)
}

func connected(t *testing.T) *consentsTest {
	t.Helper()

	c := newConsentsTest()
	c.start(t)
	_, err := c.consents.Complete(t.Context(), session, response(t, flowState))
	require.NoError(t, err)

	return c
}

// Verifies: DR-0834, DR-0835, DR-0836, DR-0831
func TestAConsentAtTheEndOfItsPeriodEndsAndItsTokensAreDeleted(t *testing.T) {
	c := connected(t)
	expires := startTime.Add(90 * 24 * time.Hour)
	c.now = expires.Add(5 * time.Minute)
	ends := &memoryEnds{toEnd: []string{consentID}, deleteOK: true}

	count, err := newEnds(c, ends).ExpireConsents(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, []string{consentID}, ends.deleted)
	events := c.events.events(t)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentExpired{ExpiredAt: expires}, domain.ConsentDataDeleted{}},
		events[len(events)-2:])
}

func TestAnEndThatFailsRunsAgainWithOnlyTheFactsThatTheStreamDoesNotHave(t *testing.T) {
	c := connected(t)
	c.now = startTime.Add(91 * 24 * time.Hour)
	ends := &memoryEnds{toEnd: []string{consentID}}

	_, err := newEnds(c, ends).ExpireConsents(t.Context())
	require.Error(t, err)

	ends.deleteOK = true
	_, err = newEnds(c, ends).ExpireConsents(t.Context())
	require.NoError(t, err)

	var expired, deleted int

	for _, e := range c.events.events(t) {
		switch e.(type) {
		case domain.ConsentExpired:
			expired++
		case domain.ConsentDataDeleted:
			deleted++
		}
	}

	assert.Equal(t, 1, expired)
	assert.Equal(t, 1, deleted)
}

// Verifies: DR-0835, DR-1244, DR-1245, DR-1250, DR-0836
func TestAfterANoticeTheExpiryOfTheUseConsentDeletesTheDataWithNoCallToTheBank(t *testing.T) {
	c := connected(t)
	expires := startTime.Add(90 * 24 * time.Hour)
	c.now = startTime.Add(24 * time.Hour)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}
	e := newNoticeEnds(c, ends, cdr)
	require.NoError(t, e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1"))

	c.now = expires.Add(-time.Second)
	_, err := e.ExpireConsents(t.Context())
	require.NoError(t, err)
	assert.Empty(t, ends.deleted, "the use consent is current until its expiry time")

	c.now = expires.Add(5 * time.Minute)
	ends.toEnd = []string{consentID}
	count, err := e.ExpireConsents(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.Equal(t, []domain.ConsentEvent{domain.ConsentExpired{ExpiredAt: expires}, domain.ConsentDataDeleted{}},
		lastEvents(t, c, 2), "the expiry has the expiry time")
	assert.Equal(t, 1, countOf[domain.CollectionEndedByBank](t, c), "the records stay after the deletion")
	assert.Empty(t, cdr.revocations)
}
