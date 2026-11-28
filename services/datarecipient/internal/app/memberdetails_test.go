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

type detailsStore struct {
	details map[int64]domain.MemberDetails
	savedAt time.Time
	err     error
}

func (s *detailsStore) MemberDetails(_ context.Context, memberID int64) (domain.MemberDetails, bool, error) {
	d, ok := s.details[memberID]
	return d, ok, s.err
}

func (s *detailsStore) SaveMemberDetails(
	_ context.Context,
	memberID int64,
	d domain.MemberDetails,
	now time.Time,
) error {
	if s.err != nil {
		return s.err
	}

	s.details[memberID] = d
	s.savedAt = now

	return nil
}

var detailsNow = time.Date(2026, time.March, 14, 10, 0, 0, 0, time.UTC)

func memberDetails(store *detailsStore) app.MemberDetails {
	return app.MemberDetails{Store: store, Now: func() time.Time { return detailsNow }}
}

func detailsForm() domain.MemberDetailsForm {
	return domain.MemberDetailsForm{
		GivenNames: "Alex", OneName: true, DateOfBirth: "1990-03-15", MobileNumber: "0412345678",
		StreetNumber: "12", StreetName: "Example Street", Suburb: "Sampletown", State: "NSW", Postcode: "2000",
	}
}

// Verifies: DR-0320, DR-0322
func TestASaveKeepsTheCheckedDetailsOfTheMember(t *testing.T) {
	store := &detailsStore{details: map[int64]domain.MemberDetails{}}

	require.NoError(t, memberDetails(store).Save(t.Context(), 7, detailsForm()))

	got, ok, err := memberDetails(store).Read(t.Context(), 7)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "+61412345678", got.MobileNumber)
	assert.Equal(t, detailsNow, store.savedAt)
}

// Verifies: DR-0326
func TestASaveOfDetailsThatDoNotObeyTheRulesKeepsNothing(t *testing.T) {
	store := &detailsStore{details: map[int64]domain.MemberDetails{}}
	form := detailsForm()
	form.DateOfBirth = "2010-01-01"

	err := memberDetails(store).Save(t.Context(), 7, form)

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)
	assert.Empty(t, store.details)
}

func TestAStoreErrorOfTheMemberDetailsIsReturned(t *testing.T) {
	store := &detailsStore{details: map[int64]domain.MemberDetails{}, err: errors.New("down")}

	require.ErrorIs(t, memberDetails(store).Save(t.Context(), 7, detailsForm()), store.err)

	_, _, err := memberDetails(store).Read(t.Context(), 7)
	require.ErrorIs(t, err, store.err)
}
