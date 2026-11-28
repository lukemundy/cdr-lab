package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// 10:00 UTC on 14 March 2026 is 9:00 pm on 14 March in Sydney (AEDT, UTC+11).
var detailsNow = time.Date(2026, time.March, 14, 10, 0, 0, 0, time.UTC)

func validForm() domain.MemberDetailsForm {
	return domain.MemberDetailsForm{
		GivenNames:   "Alex Jordan",
		FamilyName:   "Citizen",
		DateOfBirth:  "1990-03-15",
		MobileNumber: "0412 345 678",
		Unit:         "4",
		StreetNumber: "12",
		StreetName:   "Example Street",
		Suburb:       "Sampletown",
		State:        "NSW",
		Postcode:     "2000",
	}
}

func fieldErrors(t *testing.T, err error) map[string]string {
	t.Helper()

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)

	got := map[string]string{}
	for _, f := range validation.Errors {
		got[f.Field] = f.Detail
	}

	return got
}

func refusalOf(t *testing.T, form domain.MemberDetailsForm, now time.Time) map[string]string {
	t.Helper()

	_, err := domain.CheckMemberDetails(form, now)

	return fieldErrors(t, err)
}

// Verifies: DR-0320, DR-0329
func TestValidMemberDetailsAreKeptWithTheMobileNumberInE164(t *testing.T) {
	got, err := domain.CheckMemberDetails(validForm(), detailsNow)
	require.NoError(t, err)

	assert.Equal(t, domain.MemberDetails{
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
	}, got)
}

// Verifies: DR-0324
func TestANameHas1To200CharactersAndNoControlCharacter(t *testing.T) {
	form := validForm()
	form.GivenNames = strings.Repeat("é", 200)
	form.FamilyName = "李 Ō'Brien-Ngô"
	_, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err, "each other Unicode character is accepted")

	form.GivenNames = strings.Repeat("é", 200)
	got, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err, "the length counts the characters after NFC")
	assert.Equal(t, strings.Repeat("é", 200), got.GivenNames)

	form = validForm()
	form.GivenNames = "  \t "
	form.FamilyName = strings.Repeat("a", 201)
	assert.Equal(t, map[string]string{
		"givenNames": "Enter your given names",
		"familyName": "Enter a family name of 200 characters or less",
	}, refusalOf(t, form, detailsNow))

	form = validForm()
	form.GivenNames = "Alex\u0007"
	form.FamilyName = "Citi\nzen"
	assert.Equal(t, map[string]string{
		"givenNames": "Enter your given names with no control characters",
		"familyName": "Enter your family name with no control characters",
	}, refusalOf(t, form, detailsNow))
}

// Verifies: DR-0324
func TestTheMemberDetailsHaveNoSurroundingWhiteSpace(t *testing.T) {
	form := validForm()
	form.GivenNames = "  Alex  "
	form.Suburb = " Sampletown "

	got, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err)
	assert.Equal(t, "Alex", got.GivenNames)
	assert.Equal(t, "Sampletown", got.Suburb)
}

// Verifies: DR-0325
func TestAMemberWithOneNameHasNoFamilyName(t *testing.T) {
	form := validForm()
	form.OneName = true
	form.FamilyName = "Ignored"

	got, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err)
	assert.Empty(t, got.FamilyName)
	assert.True(t, got.OneName())

	form = validForm()
	form.FamilyName = ""
	assert.Equal(t, map[string]string{
		"familyName": "Enter your family name, or select I have only one name",
	}, refusalOf(t, form, detailsNow))
}

// Verifies: DR-0326
func TestAMemberIs18OrOlderOnTheDateInSydney(t *testing.T) {
	form := validForm()

	// In Sydney it is 14 March 2026, but in UTC it is still 13 March at 23:00.
	sydneyMorning := time.Date(2026, time.March, 13, 23, 0, 0, 0, time.UTC)
	form.DateOfBirth = "2008-03-14"
	_, err := domain.CheckMemberDetails(form, sydneyMorning)
	require.NoError(t, err, "the member is 18 on the date in Sydney")

	form.DateOfBirth = "2008-03-15"
	assert.Equal(t, map[string]string{
		"dateOfBirth": "You must be 18 or older to be a member",
	}, refusalOf(t, form, sydneyMorning))
}

// Verifies: DR-0327
func TestAMemberBornOn29FebruaryIs18On1MarchInAYearThatIsNotALeapYear(t *testing.T) {
	form := validForm()
	form.DateOfBirth = "2008-02-29"

	lastFebruary := time.Date(2026, time.February, 28, 2, 0, 0, 0, time.UTC)
	assert.Equal(t, map[string]string{
		"dateOfBirth": "You must be 18 or older to be a member",
	}, refusalOf(t, form, lastFebruary))

	firstMarch := time.Date(2026, time.March, 1, 2, 0, 0, 0, time.UTC)
	_, err := domain.CheckMemberDetails(form, firstMarch)
	require.NoError(t, err)
}

// Verifies: DR-0328
func TestADateOfBirthIsARealDateFrom1900AndNotInTheFuture(t *testing.T) {
	form := validForm()
	form.DateOfBirth = "1900-01-01"
	_, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err)

	for value, want := range map[string]string{
		"":           "Enter your date of birth",
		"1899-12-31": "Enter a date of birth on or after 1 January 1900",
		"2026-03-15": "Enter a date of birth that is not in the future",
		"2001-02-29": "Enter a real date of birth",
		"15/03/1990": "Enter a real date of birth",
	} {
		form.DateOfBirth = value
		assert.Equal(t, map[string]string{"dateOfBirth": want}, refusalOf(t, form, detailsNow), value)
	}
}

// Verifies: DR-0329
func TestAMobileNumberStartsWith04OrPlus614(t *testing.T) {
	form := validForm()

	for value, want := range map[string]string{
		"0412345678":       "+61412345678",
		"0412 345 678":     "+61412345678",
		"+61412345678":     "+61412345678",
		" +61 412 345 678": "+61412345678",
	} {
		form.MobileNumber = value
		got, err := domain.CheckMemberDetails(form, detailsNow)
		require.NoError(t, err, value)
		assert.Equal(t, want, got.MobileNumber, value)
	}

	refused := []string{"0212345678", "041234567", "04123456789", "+61212345678", "0412-345-678", "61412345678"}
	for _, value := range refused {
		form.MobileNumber = value
		assert.Equal(t, map[string]string{
			"mobileNumber": "Enter an Australian mobile number, for example 0412 345 678",
		}, refusalOf(t, form, detailsNow), value)
	}

	form.MobileNumber = ""
	assert.Equal(t, map[string]string{"mobileNumber": "Enter your mobile number"}, refusalOf(t, form, detailsNow))
}

// Verifies: DR-0339, DR-0340
func TestTheResidentialAddressHasItsLengthsAStateAndAPostcodeOf4Digits(t *testing.T) {
	form := validForm()
	form.Unit = ""
	_, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err, "the unit is optional")

	form = domain.MemberDetailsForm{
		GivenNames:   "Alex",
		FamilyName:   "Citizen",
		DateOfBirth:  "1990-03-15",
		MobileNumber: "0412345678",
		Unit:         strings.Repeat("u", 21),
	}
	assert.Equal(t, map[string]string{
		"unit":         "Enter a unit of 20 characters or less",
		"streetNumber": "Enter your street number",
		"streetName":   "Enter your street name",
		"suburb":       "Enter your suburb",
		"state":        "Select your state or territory",
		"postcode":     "Enter your postcode",
	}, refusalOf(t, form, detailsNow))

	form = validForm()
	form.StreetNumber = strings.Repeat("1", 21)
	form.StreetName = strings.Repeat("s", 101)
	form.Suburb = strings.Repeat("s", 101)
	form.State = "nsw"
	form.Postcode = "200"
	assert.Equal(t, map[string]string{
		"streetNumber": "Enter a street number of 20 characters or less",
		"streetName":   "Enter a street name of 100 characters or less",
		"suburb":       "Enter a suburb of 100 characters or less",
		"state":        "Select your state or territory",
		"postcode":     "Enter a postcode of 4 digits",
	}, refusalOf(t, form, detailsNow))

	for _, state := range []string{"ACT", "NSW", "NT", "QLD", "SA", "TAS", "VIC", "WA"} {
		form = validForm()
		form.State = state
		_, err := domain.CheckMemberDetails(form, detailsNow)
		require.NoError(t, err, "a postcode that does not agree with the state is not a refusal")
	}
}

// Verifies: DR-0341
func TestAPostalDeliveryAddressIsNotAResidentialAddress(t *testing.T) {
	const detail = "Enter the address where you live. " +
		"A PO Box, GPO Box, Locked Bag or Private Bag is not a residential address"

	for _, value := range []string{"PO Box 12", "po box 12", "GPO Box 1", "Locked Bag 3", "PRIVATE BAG 4"} {
		form := validForm()
		form.StreetNumber = value
		assert.Equal(t, map[string]string{"streetNumber": detail}, refusalOf(t, form, detailsNow), value)

		form = validForm()
		form.StreetName = value
		assert.Equal(t, map[string]string{"streetName": detail}, refusalOf(t, form, detailsNow), value)
	}

	form := validForm()
	form.StreetName = "Pobox Lane"
	_, err := domain.CheckMemberDetails(form, detailsNow)
	require.NoError(t, err)
}

// Verifies: DR-0002
func TestAMemberDetailsRefusalHasNoValueOfTheForm(t *testing.T) {
	form := domain.MemberDetailsForm{
		GivenNames:   "Secretgiven\u0007",
		FamilyName:   strings.Repeat("Secretfamily", 20),
		DateOfBirth:  "2020-01-01",
		MobileNumber: "0299998888",
		Unit:         strings.Repeat("Secretunit", 3),
		StreetNumber: "PO Box 777",
		StreetName:   strings.Repeat("Secretstreet", 10),
		Suburb:       strings.Repeat("Secretsuburb", 10),
		State:        "Secretstate",
		Postcode:     "Secretpostcode",
	}

	_, err := domain.CheckMemberDetails(form, detailsNow)
	require.Error(t, err)

	for _, value := range []string{"Secret", "777", "2020", "9999"} {
		assert.NotContains(t, err.Error(), value)
	}
}

// The error summary lists the errors in the sequence of the fields of the page.
// Verifies: DR-0344
func TestTheFieldErrorsAreInTheSequenceOfThePage(t *testing.T) {
	_, err := domain.CheckMemberDetails(domain.MemberDetailsForm{}, detailsNow)

	var validation domain.ValidationError
	require.ErrorAs(t, err, &validation)

	fields := make([]string, 0, len(validation.Errors))
	for _, f := range validation.Errors {
		fields = append(fields, f.Field)
	}

	assert.Equal(t, []string{
		"givenNames", "familyName", "dateOfBirth", "mobileNumber",
		"streetNumber", "streetName", "suburb", "state", "postcode",
	}, fields)
}
