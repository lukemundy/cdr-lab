package domain

import (
	"net/mail"
	"strings"
)

const maxEmailAddressLength = 254

// EmailAddress is an email address that obeys the rules of the sign-up.
type EmailAddress struct {
	// Address is the address as the consumer gave it, which the emails go to.
	Address string
	// Key is the address in lower case. It finds the member and the pending sign-ups of the address.
	Key string
}

// ParseEmailAddress returns a ValidationError for the field email.
func ParseEmailAddress(address string) (EmailAddress, error) {
	if len(address) > maxEmailAddressLength {
		return EmailAddress{}, fieldError("email", "Enter an email address of 254 characters or less")
	}

	// ParseAddress also accepts a display name and a comment, so the parsed address must be the whole input.
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Name != "" || parsed.Address != address {
		return EmailAddress{}, fieldError("email", "Enter an email address in the format name@example.test")
	}

	return EmailAddress{Address: address, Key: strings.ToLower(address)}, nil
}

// LocalPart is the part of the key before the last @.
func (a EmailAddress) LocalPart() string {
	if at := strings.LastIndex(a.Key, "@"); at >= 0 {
		return a.Key[:at]
	}

	return a.Key
}
