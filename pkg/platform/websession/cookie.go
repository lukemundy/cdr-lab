package websession

import (
	"net/http"
	"regexp"
)

// token is the token of RFC 6265, section 4.1.1, which is the syntax of a cookie name.
var token = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

// ValidName is false for a value that a cookie name cannot contain, for example a brand ID with a space.
func ValidName(name string) bool {
	return token.MatchString(name)
}

// Sessions joins a store to one session cookie.
type Sessions[S comparable] struct {
	store    *Store[S]
	name     string
	sameSite http.SameSite
}

// New adds the prefix __Host- to name.
func New[S comparable](store *Store[S], name string, sameSite http.SameSite) Sessions[S] {
	return Sessions[S]{store: store, name: "__Host-" + name, sameSite: sameSite}
}

// HasCookie is true when the request has the session cookie, also when its session is not valid.
func (s Sessions[S]) HasCookie(r *http.Request) bool {
	_, err := r.Cookie(s.name)

	return err == nil
}

func (s Sessions[S]) SubjectOf(r *http.Request) (S, bool) {
	cookie, err := r.Cookie(s.name)
	if err != nil {
		var none S
		return none, false
	}

	return s.store.Subject(cookie.Value)
}

// SessionOf gives the subject and the ID of the valid session of the request, for example to bind a flow to it.
func (s Sessions[S]) SessionOf(r *http.Request) (S, string, bool) {
	cookie, err := r.Cookie(s.name)
	if err != nil {
		var none S
		return none, "", false
	}

	subject, ok := s.store.Subject(cookie.Value)
	if !ok {
		return subject, "", false
	}

	return subject, cookie.Value, true
}

// Reserve gives a place for a sign-in or a sign-up, which replaces the session of the request, or ErrNoPlace.
func (s Sessions[S]) Reserve(r *http.Request) (*Place[S], error) {
	var current string
	if cookie, err := r.Cookie(s.name); err == nil {
		current = cookie.Value
	}

	return s.store.Reserve(current)
}

// Start starts the session in the place and sets the cookie, so that each sign-in and sign-up has a new session ID.
func (s Sessions[S]) Start(w http.ResponseWriter, place *Place[S], subject S) {
	http.SetCookie(w, s.cookie(place.Start(subject), 0))
}

func (s Sessions[S]) EndOf(r *http.Request) {
	if cookie, err := r.Cookie(s.name); err == nil {
		s.store.End(cookie.Value)
	}
}

func (s Sessions[S]) EndAllOf(subject S) {
	s.store.EndAllOf(subject)
}

func (s Sessions[S]) Expire(w http.ResponseWriter) {
	http.SetCookie(w, s.cookie("", -1))
}

// cookie has no Domain and no Expires. A maxAge of 0 gives no Max-Age, and -1 gives Max-Age=0.
func (s Sessions[S]) cookie(value string, maxAge int) *http.Cookie {
	//nolint:gosec // G124 cannot read the SameSite value of the service, and Secure and HttpOnly are set.
	return &http.Cookie{
		Name:     s.name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: s.sameSite,
	}
}
