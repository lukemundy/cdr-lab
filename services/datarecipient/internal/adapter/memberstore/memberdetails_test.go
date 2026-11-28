package memberstore_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

func details() domain.MemberDetails {
	return domain.MemberDetails{
		GivenNames:   "Alex Jordan",
		FamilyName:   "Citizen",
		DateOfBirth:  time.Date(1990, time.March, 15, 0, 0, 0, 0, time.UTC),
		MobileNumber: "+61412345678",
		Unit:         "4",
		StreetNumber: "12",
		StreetName:   "Example Street",
		Suburb:       "Sampletown",
		State:        "NSW",
		Postcode:     "2000",
	}
}

// Verifies: DR-0320, DR-0322, DR-0345
func TestTheMemberDetailsAreARowThatTheMemberCorrects(t *testing.T) {
	store, _ := newStore(t)
	m := member(t, store, "name@example.test")

	_, ok, err := store.MemberDetails(t.Context(), m.ID)
	require.NoError(t, err)
	assert.False(t, ok, "a new member has no member details")

	require.NoError(t, store.SaveMemberDetails(t.Context(), m.ID, details(), now))

	got, ok, err := store.MemberDetails(t.Context(), m.ID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, details(), got)

	corrected := details()
	corrected.FamilyName = ""
	corrected.Unit = ""
	corrected.Suburb = "Othertown"
	require.NoError(t, store.SaveMemberDetails(t.Context(), m.ID, corrected, now.Add(time.Hour)))

	got, ok, err = store.MemberDetails(t.Context(), m.ID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, corrected, got)
}

// Verifies: DR-0345
func TestTheMemberDetailsAreDeletedWithTheMember(t *testing.T) {
	store, pool := newStore(t)
	m := member(t, store, "name@example.test")
	require.NoError(t, store.SaveMemberDetails(t.Context(), m.ID, details(), now))

	_, err := pool.Exec(t.Context(), "DELETE FROM members WHERE id = $1", m.ID)
	require.NoError(t, err)

	var count int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM member_details").Scan(&count))
	assert.Zero(t, count)
}
