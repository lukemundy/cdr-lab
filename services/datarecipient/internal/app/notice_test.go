package app_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// memoryNotices finds consentID for its bank and arrangement, as the read model does.
type memoryNotices struct {
	tokensDeleted int
}

func (*memoryNotices) ConsentOfArrangement(_ context.Context, bankBrandID, arrangementID string) (string, bool, error) {
	if bankBrandID == consentBank.BrandID && arrangementID == "arrangement-1" {
		return consentID, true, nil
	}

	return "", false, nil
}

func (m *memoryNotices) DeleteTokensOfEndedCollections(context.Context) (int, error) {
	m.tokensDeleted++

	return 1, nil
}

func newNoticeEnds(c *consentsTest, ends *memoryEnds, cdr *revoker) app.ConsentEnds {
	e := newWithdrawalEnds(c, ends, cdr)
	e.Notices = &memoryNotices{}

	return e
}

// Verifies: DR-1232, DR-1243, DR-0831, DR-1234
func TestANoticeEndsTheCollectionConsentAtTheTimeOfTheReceipt(t *testing.T) {
	c := connected(t)
	c.now = startTime.Add(24 * time.Hour)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}

	err := newNoticeEnds(c, ends, cdr).ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1")

	require.NoError(t, err)
	assert.Equal(t, []domain.ConsentEvent{
		domain.CollectionEndedByBank{DataHolderBrandID: consentBank.BrandID, ReceivedAt: c.now},
	}, lastEvents(t, c, 1))
	assert.Empty(t, cdr.revocations, "the request calls no bank")
	assert.Empty(t, ends.deleted, "the request deletes no data")
}

// Verifies: DR-1231
func TestANoticeThatTheBankCannotSendIsAnInvalidArrangement(t *testing.T) {
	for name, tc := range map[string]struct{ bank, arrangement string }{
		"an unknown arrangement": {consentBank.BrandID, "arrangement-2"},
		"a different bank":       {"redgum", "arrangement-1"},
	} {
		t.Run(name, func(t *testing.T) {
			c := connected(t)

			err := newNoticeEnds(c, &memoryEnds{}, &revoker{}).ReceiveNotice(t.Context(), tc.bank, tc.arrangement)

			require.ErrorIs(t, err, app.ErrInvalidArrangement)
			assert.Zero(t, countOf[domain.CollectionEndedByBank](t, c))
		})
	}
}

// Verifies: DR-1231
func TestASecondNoticeAndANoticeAfterAWithdrawalAreInvalidArrangements(t *testing.T) {
	c := connected(t)
	e := newNoticeEnds(c, &memoryEnds{deleteOK: true}, &revoker{})
	require.NoError(t, e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1"))

	err := e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1")
	require.ErrorIs(t, err, app.ErrInvalidArrangement, "a second notice")

	w := connected(t)
	ew := newNoticeEnds(w, &memoryEnds{deleteOK: true}, &revoker{})
	_, err = ew.Withdraw(t.Context(), member, consentID)
	require.NoError(t, err)

	err = ew.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1")
	require.ErrorIs(t, err, app.ErrInvalidArrangement, "a notice after a withdrawal")
}

// Verifies: DR-1233
func TestTwoNoticesAtTheSameTimeRecordOneNotice(t *testing.T) {
	c := connected(t)
	e := newNoticeEnds(c, &memoryEnds{}, &revoker{})

	var (
		wg   sync.WaitGroup
		errs = make([]error, 2)
	)

	for i := range errs {
		wg.Go(func() { errs[i] = e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1") })
	}

	wg.Wait()

	assert.ElementsMatch(t, []bool{true, false}, []bool{errs[0] == nil, errs[1] == nil})
	assert.Equal(t, 1, countOf[domain.CollectionEndedByBank](t, c))
}

// Verifies: DR-1245, DR-1247
func TestAWithdrawalAfterANoticeCallsNoBankAndDeletesTheData(t *testing.T) {
	c := connected(t)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}
	e := newNoticeEnds(c, ends, cdr)
	require.NoError(t, e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1"))

	result, err := e.Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	assert.Equal(t, app.RevocationNone, result.Revocation)
	require.NoError(t, result.EndError)
	assert.Empty(t, cdr.revocations)
	assert.Equal(t, []string{consentID}, ends.deleted)
	assert.IsType(t, domain.ConsentDataDeleted{}, lastEvents(t, c, 1)[0])
}

// Verifies: DR-1245
func TestTheEndOfAWithdrawalAfterANoticeCallsNoBank(t *testing.T) {
	c := connected(t)
	ends := &memoryEnds{deleteOK: true}
	cdr := &revoker{}
	e := newNoticeEnds(c, ends, cdr)
	require.NoError(t, e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1"))
	require.NoError(t, app.ConsentType.Execute(t.Context(), c.events, consentID, domain.WithdrawConsent{
		Method: domain.WithdrawnOnDashboard, At: c.now,
	}))
	ends.withdrawals = []app.Withdrawal{{ConsentID: consentID, WithdrawnAt: c.now}}

	_, err := e.EndWithdrawals(t.Context())

	require.NoError(t, err)
	assert.Empty(t, cdr.revocations)
	assert.Equal(t, []string{consentID}, ends.deleted)
}

// Verifies: DR-1246
func TestTheEndOfConsentsDeletesTheTokensOfTheEndedCollections(t *testing.T) {
	c := connected(t)
	notices := &memoryNotices{}
	e := newNoticeEnds(c, &memoryEnds{}, &revoker{})
	e.Notices = notices

	count, err := e.EndNoticedCollections(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 1, count)
	assert.Equal(t, 1, notices.tokensDeleted)
}

// appendAfterRead appends a different command to the consent after read number after, or after every read from that
// read on when each is true, as a collection run does when it records its run while the request runs.
type appendAfterRead struct {
	eventsourcing.Store
	t       *testing.T
	command domain.ConsentCommand
	after   int
	each    bool
	reads   int
}

func (a *appendAfterRead) Read(
	ctx context.Context, streamType, streamID string,
) ([]eventsourcing.RecordedEvent, error) {
	recorded, err := a.Store.Read(ctx, streamType, streamID)

	a.reads++
	if a.reads == a.after || (a.each && a.reads > a.after) {
		require.NoError(a.t, app.ConsentType.Execute(ctx, a.Store, streamID, a.command))
	}

	return recorded, err
}

// Verifies: DR-1344
func TestANoticeAtTheSameTimeAsACollectionRunRecordsTheNotice(t *testing.T) {
	c := connected(t)
	e := newNoticeEnds(c, &memoryEnds{}, &revoker{})
	e.Store = &appendAfterRead{Store: c.events, t: t, after: 1, command: domain.RecordCollection{
		StartedAt: c.now, EndedAt: c.now, Trigger: domain.TriggerFirst,
	}}

	err := e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1")

	require.NoError(t, err)
	assert.Equal(t, 1, countOf[domain.CollectionEndedByBank](t, c))
}

// Verifies: DR-1344
func TestAWithdrawalAtTheSameTimeAsACollectionRunRecordsTheWithdrawal(t *testing.T) {
	c := connected(t)
	e := newNoticeEnds(c, &memoryEnds{deleteOK: true}, &revoker{})
	e.Store = &appendAfterRead{Store: c.events, t: t, after: 2, command: domain.RecordCollection{
		StartedAt: c.now, EndedAt: c.now, Trigger: domain.TriggerFirst,
	}}

	_, err := e.Withdraw(t.Context(), member, consentID)

	require.NoError(t, err)
	assert.Equal(t, 1, countOf[domain.ConsentWithdrawn](t, c))
}

// A notice that cannot record is not an invalid arrangement, because the bank does not send a notice again after a
// 422.
// Verifies: DR-1344
func TestANoticeThatAlwaysMeetsADifferentAppendIsNotAnInvalidArrangement(t *testing.T) {
	c := connected(t)
	e := newNoticeEnds(c, &memoryEnds{}, &revoker{})
	e.Store = &appendAfterRead{Store: c.events, t: t, after: 1, each: true, command: domain.RecordCollection{
		StartedAt: c.now, EndedAt: c.now, Trigger: domain.TriggerFirst,
	}}

	err := e.ReceiveNotice(t.Context(), consentBank.BrandID, "arrangement-1")

	require.ErrorIs(t, err, eventsourcing.ErrVersionConflict)
	require.NotErrorIs(t, err, app.ErrInvalidArrangement)
	assert.Zero(t, countOf[domain.CollectionEndedByBank](t, c))
}
