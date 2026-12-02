package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var sydney = func() *time.Location {
	zone, err := time.LoadLocation("Australia/Sydney")
	if err != nil {
		panic(err)
	}

	return zone
}()

// runStarter is the job queue. A consent in inProgress has a run that has not ended.
type runStarter struct {
	started    []app.CollectionRequest
	inProgress map[string]bool
	err        error
}

func (r *runStarter) StartRun(ctx context.Context, req app.CollectionRequest) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	if r.err != nil {
		return false, r.err
	}

	if r.inProgress[req.ConsentID] {
		return false, nil
	}

	r.started = append(r.started, req)

	return true, nil
}

type scheduleStore []app.ScheduledConnection

func (s scheduleStore) CurrentConnections(context.Context, time.Time) ([]app.ScheduledConnection, error) {
	return s, nil
}

// Verifies: DR-1000, DR-1001, DR-1002
func TestTheScheduleStartsOneUnattendedRunForEachConnectionThatIsDue(t *testing.T) {
	now := time.Date(2026, 11, 30, 5, 59, 0, 0, sydney)
	today := time.Date(2026, 11, 30, 1, 0, 0, 0, sydney)
	yesterday := today.Add(-24 * time.Hour)
	runs := &runStarter{inProgress: map[string]bool{"in-progress": true}}

	started, err := app.CollectionSchedule{
		Connections: scheduleStore{
			{ConsentID: "never"},
			{ConsentID: "yesterday", LastScheduledAt: &yesterday},
			{ConsentID: "today", LastScheduledAt: &today},
			{ConsentID: "in-progress"},
		},
		Runs: runs, Now: func() time.Time { return now },
	}.StartDue(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 2, started)
	assert.Equal(t, []app.CollectionRequest{
		{ConsentID: "never", Trigger: domain.TriggerScheduled},
		{ConsentID: "yesterday", Trigger: domain.TriggerScheduled},
	}, runs.started, "an unattended run has no customer")
}

// Verifies: DR-1000
func TestTheScheduleStartsNoRunInTheHighTrafficPeriod(t *testing.T) {
	runs := &runStarter{}

	started, err := app.CollectionSchedule{
		Connections: scheduleStore{{ConsentID: "never"}}, Runs: runs,
		Now: func() time.Time { return time.Date(2026, 11, 30, 6, 0, 0, 0, sydney) },
	}.StartDue(t.Context())

	require.NoError(t, err)
	assert.Zero(t, started)
}

func TestAFailedStartDoesNotStopTheOtherRuns(t *testing.T) {
	runs := &runStarter{err: errors.New("insert failed")}

	_, err := app.CollectionSchedule{
		Connections: scheduleStore{{ConsentID: "a"}, {ConsentID: "b"}}, Runs: runs,
		Now: func() time.Time { return time.Date(2026, 11, 30, 5, 59, 0, 0, sydney) },
	}.StartDue(t.Context())

	require.ErrorContains(t, err, "insert failed")
}

func memberRunTest(t *testing.T) (*collectionsTest, *runStarter, app.Consents) {
	t.Helper()

	c := newCollectionsTest(t)
	runs := &runStarter{inProgress: map[string]bool{}}

	return c, runs, app.Consents{Store: c.events, Runs: runs, Now: c.clock.Now}
}

// Verifies: DR-1004, DR-1006
func TestAMemberStartsARunWithTheirHeaders(t *testing.T) {
	_, runs, consents := memberRunTest(t)

	run, err := consents.RequestRun(t.Context(), member, consentID, customer, false)

	require.NoError(t, err)
	assert.Equal(t, app.MemberRun{Started: true}, run)
	assert.Equal(t, []app.CollectionRequest{
		{ConsentID: consentID, Trigger: domain.TriggerMember, Customer: &customer},
	}, runs.started)
}

// Verifies: DR-1345
func TestAMemberStartsARunThatGetsAllTransactions(t *testing.T) {
	_, runs, consents := memberRunTest(t)

	run, err := consents.RequestRun(t.Context(), member, consentID, customer, true)

	require.NoError(t, err)
	assert.True(t, run.Started)
	assert.Equal(t, []app.CollectionRequest{
		{ConsentID: consentID, Trigger: domain.TriggerMember, Full: true, Customer: &customer},
	}, runs.started)
}

// Verifies: DR-1005
func TestAMemberStartsNoRunWithin15SecondsOfTheStartOfTheLastRunThatTheMemberWasPresentFor(t *testing.T) {
	c, runs, consents := memberRunTest(t)
	c.run(t, domain.TriggerFirst, &customer)

	c.clock.now = startTime.Add(14 * time.Second)
	run, err := consents.RequestRun(t.Context(), member, consentID, customer, false)
	require.NoError(t, err)
	assert.Equal(t, app.MemberRun{AvailableAt: startTime.Add(15 * time.Second)}, run)
	assert.Empty(t, runs.started)

	c.clock.now = startTime.Add(15 * time.Second)
	run, err = consents.RequestRun(t.Context(), member, consentID, customer, false)
	require.NoError(t, err)
	assert.True(t, run.Started)
}

// Verifies: DR-1008
func TestAMemberStartsNoRunWhileARunIsInProgress(t *testing.T) {
	_, runs, consents := memberRunTest(t)
	runs.inProgress[consentID] = true

	run, err := consents.RequestRun(t.Context(), member, consentID, customer, false)

	require.NoError(t, err)
	assert.Equal(t, app.MemberRun{}, run)
}

// Verifies: DR-1021, DR-1025
func TestAMemberStartsNoRunOfAConnectionThatNeedsAttentionOrIsNotTheirs(t *testing.T) {
	c, runs, consents := memberRunTest(t)

	_, err := consents.RequestRun(t.Context(), member+1, consentID, customer, false)
	require.ErrorIs(t, err, domain.ErrConsentNotFound, "the connection of a different member")

	_, err = consents.RequestRun(t.Context(), member, "unknown", customer, false)
	require.ErrorIs(t, err, domain.ErrConsentNotFound)

	c.refresher.err = cdrclient.ErrGrantEnded
	c.run(t, domain.TriggerScheduled, nil)

	_, err = consents.RequestRun(t.Context(), member, consentID, customer, false)
	require.ErrorIs(t, err, app.ErrNeedsAttention)
	assert.Empty(t, runs.started)

	expired := newCollectionsTest(t)
	require.NoError(t, app.ConsentType.Execute(t.Context(), expired.events, consentID, domain.ExpireConsent{
		At: startTime.Add(91 * 24 * time.Hour),
	}))

	_, err = app.Consents{Store: expired.events, Runs: runs, Now: expired.clock.Now}.
		RequestRun(t.Context(), member, consentID, customer, false)
	require.ErrorIs(t, err, domain.ErrConsentNotFound, "an expired consent")
}

// Verifies: DR-1249
func TestAMemberStartsNoRunFromTheExpiryTimeAlsoBeforeTheRecordOfTheExpiry(t *testing.T) {
	c, runs, consents := memberRunTest(t)
	c.clock.now = consentExpiresAt.Add(time.Second)

	_, err := consents.RequestRun(t.Context(), member, consentID, customer, false)

	require.ErrorIs(t, err, domain.ErrConsentNotFound)
	assert.Empty(t, runs.started)
}

// Verifies: DR-1004
func TestTheStartOfARunDoesNotStopWhenTheBrowserCancelsTheRequest(t *testing.T) {
	_, runs, consents := memberRunTest(t)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	run, err := consents.RequestRun(ctx, member, consentID, customer, false)

	require.NoError(t, err)
	assert.True(t, run.Started)
	assert.Len(t, runs.started, 1)
}
