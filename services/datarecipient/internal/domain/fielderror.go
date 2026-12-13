package domain

import "strings"

// FieldError holds no value from the request, because the text can go to telemetry.
type FieldError struct {
	Field string
	// Detail is one plain-language sentence that the web app shows at the field.
	Detail string
}

type ValidationError struct {
	Errors []FieldError
}

func (e ValidationError) Error() string {
	details := make([]string, 0, len(e.Errors))
	for _, f := range e.Errors {
		details = append(details, f.Detail)
	}

	return strings.Join(details, "; ")
}

func fieldError(field, detail string) ValidationError {
	return ValidationError{Errors: []FieldError{{Field: field, Detail: detail}}}
}
