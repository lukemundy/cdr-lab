package domain

import (
	_ "embed"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	minPasswordCharacters = 15
	maxPasswordCharacters = 128
)

// blocklistFile has the passwords of 15 to 128 characters of the SecLists file
// Passwords/Common-Credentials/xato-net-10-million-passwords-1000000.txt (commit ba0ab41), in the sequence of the
// file, after NFC and in lower case, with no duplicates. blocklist/LICENCE.md is the licence of SecLists.
//
//go:embed blocklist/blocklist.txt
var blocklistFile string

var blocklist = func() map[string]struct{} {
	entries := Blocklist()
	set := make(map[string]struct{}, len(entries))

	for _, entry := range entries {
		set[entry] = struct{}{}
	}

	return set
}()

func Blocklist() []string {
	return strings.Fields(blocklistFile)
}

// PasswordContext has the values that a password must not be.
type PasswordContext struct {
	BrandName string
	Email     EmailAddress
}

// NormalisePassword gives the password in NFC, the form of each hash.
func NormalisePassword(password string) string {
	return norm.NFC.String(password)
}

// CheckPassword returns the password in NFC, or a ValidationError for the field password. The error says why.
func CheckPassword(password string, context PasswordContext) (string, error) {
	password = NormalisePassword(password)
	length := utf8.RuneCountInString(password)

	refuse := func(detail string) (string, error) { return "", fieldError("password", detail) }

	switch {
	case length == 0:
		return refuse("Enter a password")
	case length < minPasswordCharacters:
		return refuse("Enter a password of 15 characters or more")
	case length > maxPasswordCharacters:
		return refuse("Enter a password of 128 characters or less")
	}

	folded := fold(password)

	switch {
	case isOneRepeatedCharacter(folded):
		return refuse("This password repeats one character. Choose a different password")
	case folded == fold(context.BrandName):
		return refuse("This password is the name of " + context.BrandName + ". Choose a different password")
	case slices.Contains([]string{fold(context.Email.Key), fold(context.Email.LocalPart())}, folded):
		return refuse("This password is your email address or a part of it. Choose a different password")
	}

	if _, common := blocklist[folded]; common {
		return refuse("This password is too common. Choose a different password")
	}

	return password, nil
}

func isOneRepeatedCharacter(password string) bool {
	first, _ := utf8.DecodeRuneInString(password)

	return strings.Trim(password, string(first)) == ""
}

// fold gives the form of a value for a comparison with no difference of case, the form of the blocklist.
func fold(value string) string {
	return strings.ToLower(norm.NFC.String(value))
}
