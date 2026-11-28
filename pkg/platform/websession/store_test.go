package websession_test

import (
	"encoding/base64"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/pkg/platform/websession"
)

func newTestStore(limit int) (*websession.Store[string], *time.Time) {
	clock := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)

	return websession.NewStore[string](limit, 24*time.Hour, func() time.Time { return clock }), &clock
}

func start(t *testing.T, store *websession.Store[string], subject string) string {
	t.Helper()

	place, err := store.Reserve("")
	require.NoError(t, err)

	return place.Start(subject)
}

// Verifies: SESS-0002
func TestASessionIDHas256RandomBits(t *testing.T) {
	store, _ := newTestStore(10)

	first, second := start(t, store, "00000001"), start(t, store, "00000001")

	raw, err := base64.RawURLEncoding.DecodeString(first)
	require.NoError(t, err)
	assert.Len(t, raw, 32)
	assert.NotEqual(t, first, second)
}

// Verifies: SESS-0001, SESS-0007
func TestASessionGivesItsSubjectUntilItEnds(t *testing.T) {
	store, _ := newTestStore(10)
	id := start(t, store, "00000001")

	subject, ok := store.Subject(id)
	require.True(t, ok)
	assert.Equal(t, "00000001", subject)

	store.End(id)

	_, ok = store.Subject(id)
	assert.False(t, ok)
}

// Verifies: SESS-0008
func TestASessionEnds24HoursAfterItsStartWithNoInactivityTimeout(t *testing.T) {
	store, clock := newTestStore(10)
	id := start(t, store, "00000001")

	*clock = clock.Add(23*time.Hour + 59*time.Minute)
	_, ok := store.Subject(id)
	assert.True(t, ok)

	*clock = clock.Add(time.Minute)
	_, ok = store.Subject(id)
	assert.False(t, ok)
}

// Verifies: SESS-0005
func TestAFullStoreRefusesANewSessionAndKeepsTheSessionsThatDidNotEnd(t *testing.T) {
	store, _ := newTestStore(2)
	first := start(t, store, "00000001")
	start(t, store, "00000002")

	_, err := store.Reserve("")
	require.ErrorIs(t, err, websession.ErrNoPlace)

	_, ok := store.Subject(first)
	assert.True(t, ok)
}

// Verifies: SESS-0005
func TestAFullStoreRemovesTheSessionsThatEndedBeforeItRefuses(t *testing.T) {
	store, clock := newTestStore(2)
	start(t, store, "00000001")

	*clock = clock.Add(12 * time.Hour)
	second := start(t, store, "00000002")
	*clock = clock.Add(12 * time.Hour)

	start(t, store, "00000003")

	_, ok := store.Subject(second)
	assert.True(t, ok)
}

func TestAReservationTakesAPlaceUntilItStartsOrIsReleased(t *testing.T) {
	store, _ := newTestStore(1)

	place, err := store.Reserve("")
	require.NoError(t, err)
	_, err = store.Reserve("")
	require.ErrorIs(t, err, websession.ErrNoPlace)

	place.Release()
	place.Release()

	place, err = store.Reserve("")
	require.NoError(t, err)
	place.Start("00000001")
	place.Release()

	_, err = store.Reserve("")
	assert.ErrorIs(t, err, websession.ErrNoPlace)
}

// Verifies: SESS-0005
func TestParallelReservationsDoNotGoAboveTheLimit(t *testing.T) {
	store, _ := newTestStore(50)

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		granted int
	)

	for range 200 {
		wg.Go(func() {
			if _, err := store.Reserve(""); err == nil {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		})
	}

	wg.Wait()
	assert.Equal(t, 50, granted)
}

// Verifies: SESS-0005, SESS-0006
func TestAFullStoreGivesThePlaceOfTheValidSessionOfTheRequestAndEndsItOnlyAtTheStart(t *testing.T) {
	store, _ := newTestStore(2)
	current := start(t, store, "00000001")
	other := start(t, store, "00000002")

	place, err := store.Reserve(current)
	require.NoError(t, err)

	_, ok := store.Subject(current)
	assert.True(t, ok, "the session stays until the new session starts")

	place.Release()

	_, ok = store.Subject(current)
	assert.True(t, ok, "a release keeps the session")

	place, err = store.Reserve(current)
	require.NoError(t, err)

	_, err = store.Reserve(current)
	require.ErrorIs(t, err, websession.ErrNoPlace, "the place of one session is free for one reservation only")

	_, err = store.Reserve(other + "x")
	require.ErrorIs(t, err, websession.ErrNoPlace, "a session ID that is not valid has no place")

	id := place.Start("00000001")

	_, ok = store.Subject(current)
	assert.False(t, ok)

	_, ok = store.Subject(id)
	assert.True(t, ok)

	_, err = store.Reserve("")
	assert.ErrorIs(t, err, websession.ErrNoPlace, "the store stays at its limit")
}

// Verifies: SESS-0003
func TestAStartEndsTheSessionOfTheRequestAlsoWhenTheStoreIsNotFull(t *testing.T) {
	store, _ := newTestStore(10)
	current := start(t, store, "00000001")

	place, err := store.Reserve(current)
	require.NoError(t, err)
	place.Start("00000001")

	_, ok := store.Subject(current)
	assert.False(t, ok)
}

// Verifies: SESS-0005
func TestParallelReservationsForOneSessionTakeItsPlaceOnce(t *testing.T) {
	store, _ := newTestStore(1)
	current := start(t, store, "00000001")

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		granted int
	)

	for range 50 {
		wg.Go(func() {
			if _, err := store.Reserve(current); err == nil {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		})
	}

	wg.Wait()
	assert.Equal(t, 1, granted)
}

// Verifies: SESS-0006
func TestAPlaceFromAStoreThatWasNotFullDoesNotFreeThePlaceThatADifferentReservationTook(t *testing.T) {
	store, _ := newTestStore(2)
	current := start(t, store, "00000001")

	first, err := store.Reserve(current)
	require.NoError(t, err, "the store is not full")

	_, err = store.Reserve(current)
	require.NoError(t, err, "the full store gives the place of the session")

	first.Release()

	_, err = store.Reserve(current)
	assert.ErrorIs(t, err, websession.ErrNoPlace, "the second reservation still holds the place of the session")
}

// Verifies: SESS-0004
func TestASubjectCanHaveMoreThanOneSession(t *testing.T) {
	store, _ := newTestStore(10)
	first, second := start(t, store, "00000001"), start(t, store, "00000001")

	_, ok := store.Subject(first)
	assert.True(t, ok)

	_, ok = store.Subject(second)
	assert.True(t, ok)
}

// Verifies: SESS-0012
func TestEndAllOfEndsEachSessionOfTheSubjectAndKeepsTheSessionsOfOtherSubjects(t *testing.T) {
	store, _ := newTestStore(10)
	first, second := start(t, store, "00000001"), start(t, store, "00000001")
	other := start(t, store, "00000002")

	store.EndAllOf("00000001")

	for _, id := range []string{first, second} {
		_, ok := store.Subject(id)
		assert.False(t, ok)
	}

	_, ok := store.Subject(other)
	assert.True(t, ok)
}
