package webapp_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

type fakeMemberDetails struct {
	details  map[int64]domain.MemberDetails
	form     domain.MemberDetailsForm
	memberID int64
	err      error
}

func (f *fakeMemberDetails) Read(_ context.Context, memberID int64) (domain.MemberDetails, bool, error) {
	d, ok := f.details[memberID]
	return d, ok, f.err
}

func (f *fakeMemberDetails) Save(_ context.Context, memberID int64, form domain.MemberDetailsForm) error {
	f.memberID, f.form = memberID, form

	if f.err != nil {
		return f.err
	}

	_, err := domain.CheckMemberDetails(form, time.Date(2026, time.March, 14, 0, 0, 0, 0, time.UTC))

	return err
}

const detailsBody = `{"givenNames": "Alex", "familyName": "", "oneName": true, "dateOfBirth": "1990-03-15",
	"mobileNumber": "0412 345 678", "unit": "", "streetNumber": "12", "streetName": "Example Street",
	"suburb": "Sampletown", "state": "NSW", "postcode": "2000"}`

func detailsSite(t *testing.T, details *fakeMemberDetails) (site, *http.Cookie) {
	t.Helper()

	s := newSite(&fakeSignIns{}, nil)
	s.ports.MemberDetails = details

	return s, sessionCookie(t, s.signIn(t, "correct"))
}

// Verifies: DR-0321, DR-0412
func TestAMemberWithNoDetailsGets404AndNoSessionGets403(t *testing.T) {
	s, cookie := detailsSite(t, &fakeMemberDetails{details: map[int64]domain.MemberDetails{}})

	r := s.do(t, http.MethodGet, "/api/member-details", "", cookie)
	assert.Equal(t, http.StatusNotFound, r.rec.Code)

	assert.Equal(t, http.StatusForbidden, s.do(t, http.MethodGet, "/api/member-details", "").rec.Code)
	assert.Equal(t, http.StatusForbidden, s.do(t, http.MethodPut, "/api/member-details", detailsBody).rec.Code)
}

// Verifies: DR-0320, DR-0322
func TestTheMemberDetailsOfTheSessionAreRead(t *testing.T) {
	details := &fakeMemberDetails{details: map[int64]domain.MemberDetails{memberID: {
		GivenNames:   "Alex",
		DateOfBirth:  time.Date(1990, time.March, 15, 0, 0, 0, 0, time.UTC),
		MobileNumber: "+61412345678",
		StreetNumber: "12",
		StreetName:   "Example Street",
		Suburb:       "Sampletown",
		State:        "NSW",
		Postcode:     "2000",
	}}}
	s, cookie := detailsSite(t, details)

	r := s.do(t, http.MethodGet, "/api/member-details", "", cookie)

	require.Equal(t, http.StatusOK, r.rec.Code)
	assert.JSONEq(t, `{"givenNames": "Alex", "familyName": "", "oneName": true, "dateOfBirth": "1990-03-15",
		"mobileNumber": "+61412345678", "unit": "", "streetNumber": "12", "streetName": "Example Street",
		"suburb": "Sampletown", "state": "NSW", "postcode": "2000"}`, r.rec.Body.String())
}

// Verifies: DR-0322, DR-0411, DR-0003
func TestAPutSavesTheDetailsOfTheMemberOfTheSession(t *testing.T) {
	details := &fakeMemberDetails{}
	s, cookie := detailsSite(t, details)

	r := s.do(t, http.MethodPut, "/api/member-details", detailsBody, cookie)

	require.Equal(t, http.StatusNoContent, r.rec.Code)
	assert.Equal(t, memberID, details.memberID)
	assert.Equal(t, domain.MemberDetailsForm{
		GivenNames: "Alex", OneName: true, DateOfBirth: "1990-03-15", MobileNumber: "0412 345 678",
		StreetNumber: "12", StreetName: "Example Street", Suburb: "Sampletown", State: "NSW", Postcode: "2000",
	}, details.form)
	assert.Equal(t, "succeeded", r.span["app.outcome"])
}

// Verifies: DR-0326, DR-0344, DR-0003
func TestARefusedValueGivesAFieldErrorAtItsField(t *testing.T) {
	s, cookie := detailsSite(t, &fakeMemberDetails{})

	r := s.do(t, http.MethodPut, "/api/member-details",
		`{"givenNames": "Alex", "familyName": "Citizen", "oneName": false, "dateOfBirth": "2010-01-01",
		"mobileNumber": "0412345678", "unit": "", "streetNumber": "PO Box 3", "streetName": "Example Street",
		"suburb": "Sampletown", "state": "NSW", "postcode": "2000"}`, cookie)

	require.Equal(t, http.StatusBadRequest, r.rec.Code)
	assert.Contains(t, r.rec.Body.String(),
		`{"pointer":"#/dateOfBirth","detail":"You must be 18 or older to be a member"}`)
	assert.Contains(t, r.rec.Body.String(), `"pointer":"#/streetNumber"`)
	assert.Equal(t, "refused", r.span["app.outcome"])
}

func TestASaveOrAReadThatFailsGives500(t *testing.T) {
	s, cookie := detailsSite(t, &fakeMemberDetails{err: errors.New("the database is down")})

	r := s.do(t, http.MethodPut, "/api/member-details", detailsBody, cookie)
	assert.Equal(t, http.StatusInternalServerError, r.rec.Code)
	assert.Equal(t, "failed", r.span["app.outcome"])

	assert.Equal(t, http.StatusInternalServerError, s.do(t, http.MethodGet, "/api/member-details", "", cookie).rec.Code)
}
