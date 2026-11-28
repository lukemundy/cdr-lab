package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"

	// The age of a member is on the date in Sydney on each server, also on a server with no time zone database.
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	maxNameCharacters         = 200
	maxUnitCharacters         = 20
	maxStreetNumberCharacters = 20
	maxPlaceCharacters        = 100
	minimumAge                = 18
)

var (
	sydney = mustLoadLocation("Australia/Sydney")

	earliestDateOfBirth = time.Date(1900, time.January, 1, 0, 0, 0, 0, time.UTC)

	// A mobile number with no spaces (services/datarecipient/design/sign-up.md, DR-0329).
	mobileNumber = regexp.MustCompile(`^(?:04[0-9]{8}|\+614[0-9]{8})$`)
	postcode     = regexp.MustCompile(`^[0-9]{4}$`)

	states = []string{"ACT", "NSW", "NT", "QLD", "SA", "TAS", "VIC", "WA"}

	postalDeliveryPrefixes = []string{"po box", "gpo box", "locked bag", "private bag"}
)

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}

// MemberDetailsForm has the values of the member details as the member gave them.
type MemberDetailsForm struct {
	GivenNames   string
	FamilyName   string
	OneName      bool
	DateOfBirth  string
	MobileNumber string
	Unit         string
	StreetNumber string
	StreetName   string
	Suburb       string
	State        string
	Postcode     string
}

type MemberDetails struct {
	GivenNames string
	// FamilyName is empty for a member with one name.
	FamilyName string
	// DateOfBirth is at midnight UTC.
	DateOfBirth time.Time
	// MobileNumber is in the E.164 form, for example +61412345678.
	MobileNumber string
	Unit         string
	StreetNumber string
	StreetName   string
	Suburb       string
	State        string
	Postcode     string
}

func (d MemberDetails) OneName() bool {
	return d.FamilyName == ""
}

// CheckMemberDetails returns a ValidationError with an error for each field that does not obey the rules, in the
// sequence of the page. now gives the date of the age check, in Sydney.
func CheckMemberDetails(form MemberDetailsForm, now time.Time) (MemberDetails, error) {
	var c checker

	details := MemberDetails{
		GivenNames: c.name("givenNames", "given names", form.GivenNames,
			"Enter given names of 200 characters or less"),
		FamilyName:   c.familyName(form),
		DateOfBirth:  c.dateOfBirth(strings.TrimSpace(form.DateOfBirth), now),
		MobileNumber: c.mobileNumber(form.MobileNumber),
		Unit: c.length("unit", strings.TrimSpace(form.Unit), maxUnitCharacters,
			"", "Enter a unit of 20 characters or less"),
		StreetNumber: c.street("streetNumber", form.StreetNumber, maxStreetNumberCharacters,
			"Enter your street number", "Enter a street number of 20 characters or less"),
		StreetName: c.street("streetName", form.StreetName, maxPlaceCharacters,
			"Enter your street name", "Enter a street name of 100 characters or less"),
		Suburb: c.length("suburb", strings.TrimSpace(form.Suburb), maxPlaceCharacters,
			"Enter your suburb", "Enter a suburb of 100 characters or less"),
		State:    c.state(strings.TrimSpace(form.State)),
		Postcode: c.postcode(strings.TrimSpace(form.Postcode)),
	}

	if len(c.errors) > 0 {
		return MemberDetails{}, ValidationError{Errors: c.errors}
	}

	return details, nil
}

// checker collects the field errors of a form. No detail has a value of the form, because the text can go to
// telemetry.
type checker struct {
	errors []FieldError
}

func (c *checker) refuse(field, detail string) {
	c.errors = append(c.errors, FieldError{Field: field, Detail: detail})
}

// length refuses a value with more than maximum characters, and an empty value when empty is not "".
func (c *checker) length(field, value string, maximum int, empty, tooLong string) string {
	switch {
	case value == "" && empty != "":
		c.refuse(field, empty)
	case utf8.RuneCountInString(value) > maximum:
		c.refuse(field, tooLong)
	}

	return value
}

func (c *checker) name(field, what, value, tooLong string) string {
	value = norm.NFC.String(strings.TrimSpace(value))

	if strings.ContainsFunc(value, unicode.IsControl) {
		c.refuse(field, "Enter your "+what+" with no control characters")
		return value
	}

	return c.length(field, value, maxNameCharacters, "Enter your "+what, tooLong)
}

func (c *checker) familyName(form MemberDetailsForm) string {
	switch {
	case form.OneName:
		return ""
	case strings.TrimSpace(form.FamilyName) == "":
		c.refuse("familyName", "Enter your family name, or select I have only one name")
		return ""
	default:
		return c.name("familyName", "family name", form.FamilyName, "Enter a family name of 200 characters or less")
	}
}

func (c *checker) street(field, value string, maximum int, empty, tooLong string) string {
	value = strings.TrimSpace(value)

	lower := strings.ToLower(value)

	postal := slices.ContainsFunc(postalDeliveryPrefixes, func(prefix string) bool {
		return strings.HasPrefix(lower, prefix)
	})
	if postal {
		c.refuse(field, "Enter the address where you live. "+
			"A PO Box, GPO Box, Locked Bag or Private Bag is not a residential address")

		return value
	}

	return c.length(field, value, maximum, empty, tooLong)
}

// dateOfBirth compares dates, not times: the date of now in Sydney with the date of birth.
func (c *checker) dateOfBirth(value string, now time.Time) time.Time {
	if value == "" {
		c.refuse("dateOfBirth", "Enter your date of birth")
		return time.Time{}
	}

	born, err := time.Parse(time.DateOnly, value)
	if err != nil {
		c.refuse("dateOfBirth", "Enter a real date of birth")
		return time.Time{}
	}

	year, month, day := now.In(sydney).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	// time.Date makes 29 February of a year that is not a leap year into 1 March (DR-0327).
	adult := time.Date(born.Year()+minimumAge, born.Month(), born.Day(), 0, 0, 0, 0, time.UTC)

	switch {
	case born.Before(earliestDateOfBirth):
		c.refuse("dateOfBirth", "Enter a date of birth on or after 1 January 1900")
	case born.After(today):
		c.refuse("dateOfBirth", "Enter a date of birth that is not in the future")
	case adult.After(today):
		c.refuse("dateOfBirth", "You must be 18 or older to be a member")
	}

	return born
}

func (c *checker) mobileNumber(value string) string {
	value = strings.ReplaceAll(value, " ", "")

	switch {
	case value == "":
		c.refuse("mobileNumber", "Enter your mobile number")
	case !mobileNumber.MatchString(value):
		c.refuse("mobileNumber", "Enter an Australian mobile number, for example 0412 345 678")
	case strings.HasPrefix(value, "0"):
		return "+61" + value[1:]
	}

	return value
}

func (c *checker) state(value string) string {
	if !slices.Contains(states, value) {
		c.refuse("state", "Select your state or territory")
	}

	return value
}

func (c *checker) postcode(value string) string {
	switch {
	case value == "":
		c.refuse("postcode", "Enter your postcode")
	case !postcode.MatchString(value):
		c.refuse("postcode", "Enter a postcode of 4 digits")
	}

	return value
}
