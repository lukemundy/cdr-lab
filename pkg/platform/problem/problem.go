// Package problem writes RFC 9457 problem details for the HTTP interfaces that the CDR does not define.
package problem

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

const (
	// The anchor is the identifier of the rule, so the URI stays when a specification moves.
	fieldErrorsType   = "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0002"
	fieldErrorsTitle  = "Values in the request are not valid"
	fieldErrorsDetail = "One or more values in the request are not valid."
	sessionEndedType  = "https://github.com/lukemundy/cdr-lab/blob/main/pkg/platform/problem/DESIGN.md#prob-0010"
	sessionEndedTitle = "The session ended"
)

// Write uses the type about:blank, so that the title is the HTTP status phrase.
func Write(w http.ResponseWriter, status int, detail string) {
	writeTyped(w, "about:blank", http.StatusText(status), status, detail)
}

func writeTyped(w http.ResponseWriter, typeURI, title string, status int, detail string) {
	write(w, status, struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}{Type: typeURI, Title: title, Status: status, Detail: detail})
}

// WriteBodyRefusal writes 413 when err comes from a body that is larger than its limit, and 400 with detail for each
// other err, also nil.
func WriteBodyRefusal(w http.ResponseWriter, err error, detail string) {
	if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
		Write(w, http.StatusRequestEntityTooLarge, "The request body is larger than "+formatSize(tooLarge.Limit)+".")
		return
	}

	Write(w, http.StatusBadRequest, detail)
}

func formatSize(limit int64) string {
	switch {
	case limit%(1<<20) == 0:
		return strconv.FormatInt(limit>>20, 10) + " MiB"
	case limit%(1<<10) == 0:
		return strconv.FormatInt(limit>>10, 10) + " KiB"
	default:
		return strconv.FormatInt(limit, 10) + " bytes"
	}
}

// WriteSessionEnded is for a request with a session cookie whose session ended, so that a UI can tell it apart from a
// request with no session.
func WriteSessionEnded(w http.ResponseWriter, status int, detail string) {
	writeTyped(w, sessionEndedType, sessionEndedTitle, status, detail)
}

// WriteUnexpected does not log or show the message of err, because database errors can contain query arguments.
func WriteUnexpected(w http.ResponseWriter, r *http.Request, err error, detail string) {
	attrs := []any{"error.type", ErrorTypes(err), "http.request.method", r.Method}

	// The pattern of a ServeMux route can start with a method, for example "POST /api/session".
	if _, route, ok := strings.Cut(r.Pattern, " "); ok {
		attrs = append(attrs, "http.route", route)
	} else if r.Pattern != "" {
		attrs = append(attrs, "http.route", r.Pattern)
	}

	var database interface{ SQLState() string }
	if errors.As(err, &database) {
		attrs = append(attrs, "db.response.status_code", database.SQLState())
	}

	// A client that ends the request, for example with a new page, also ends each database call of the request.
	if r.Context().Err() != nil {
		slog.InfoContext(r.Context(), "the client ended the request before the response", attrs...)
	} else {
		slog.ErrorContext(r.Context(), "request failed", attrs...)
	}

	Write(w, http.StatusInternalServerError, detail)
}

// ErrorTypes gives the Go type of each error in the tree of err, for example
// "*fmt.wrapErrors *errors.errorString *net.OpError".
func ErrorTypes(err error) string {
	types := []string{fmt.Sprintf("%T", err)}

	switch wrapped := err.(type) { //nolint:errorlint // the function walks the tree of err itself
	case interface{ Unwrap() error }:
		if inner := wrapped.Unwrap(); inner != nil {
			types = append(types, ErrorTypes(inner))
		}
	case interface{ Unwrap() []error }:
		for _, inner := range wrapped.Unwrap() {
			types = append(types, ErrorTypes(inner))
		}
	}

	return strings.Join(types, " ")
}

type FieldError struct {
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

// FieldPointer gives the JSON Pointer of a field name with a dot between the names of nested fields.
func FieldPointer(field string) string {
	return "#/" + strings.ReplaceAll(field, ".", "/")
}

// WriteFieldErrors writes the problem of Write when errs is empty. An empty detail gives a general detail.
func WriteFieldErrors(w http.ResponseWriter, status int, detail string, errs []FieldError) {
	if len(errs) == 0 {
		Write(w, status, detail)
		return
	}

	if detail == "" {
		detail = fieldErrorsDetail
	}

	write(w, status, struct {
		Type   string       `json:"type"`
		Title  string       `json:"title"`
		Status int          `json:"status"`
		Detail string       `json:"detail"`
		Errors []FieldError `json:"errors"`
	}{Type: fieldErrorsType, Title: fieldErrorsTitle, Status: status, Detail: detail, Errors: errs})
}

func write(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
