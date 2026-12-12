// Package websession keeps a lab web UI's signed-in sessions in process memory and ties them to a session cookie.
//
// The specification is pkg/platform/websession/DESIGN.md.
package websession

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

const idBytes = 32

// ErrNoPlace is the error that a reservation returns when the store is full.
var ErrNoPlace = errors.New("the store has the maximum number of sessions")

type session[S comparable] struct {
	subject S
	endsAt  time.Time
}

// Store keeps sessions in memory, so it suits one instance and loses them on restart. A full store refuses a new
// session, so that many sign-ins cannot end other users' sessions. S is the subject of a session, for example a
// customer number.
type Store[S comparable] struct {
	mu       sync.Mutex
	sessions map[string]session[S]
	// reserved is the number of places that sign-ins and sign-ups hold before their sessions start.
	reserved int
	// taken holds each session whose place a reservation holds in a full store.
	taken    map[string]bool
	limit    int
	lifetime time.Duration
	now      func() time.Time
}

// NewStore returns a store of at most limit sessions that have not ended. Each session ends lifetime after it starts.
func NewStore[S comparable](limit int, lifetime time.Duration, now func() time.Time) *Store[S] {
	return &Store[S]{
		sessions: map[string]session[S]{}, taken: map[string]bool{}, limit: limit, lifetime: lifetime, now: now,
	}
}

// Place is a reserved place in the store. A sign-up reserves it before it creates its subject, so that a full store
// creates no subject.
type Place[S comparable] struct {
	store *Store[S]
	// replaces is the request's session, which ends when the new session starts.
	replaces string
	// takesPlace is true when the place is the one that replaces holds in a full store.
	takesPlace bool
	once       sync.Once
}

// Reserve returns ErrNoPlace when the store is full. The valid session current ends when the new session starts, so a
// full store hands its place to one reservation.
func (s *Store[S]) Reserve(current string) (*Place[S], error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := &Place[S]{store: s, replaces: current}

	if s.full() {
		if !s.valid(current) || s.taken[current] {
			return nil, ErrNoPlace
		}

		s.taken[current] = true
		p.takesPlace = true
	}

	s.reserved++

	return p, nil
}

func (s *Store[S]) valid(id string) bool {
	session, ok := s.sessions[id]

	return ok && s.now().Before(session.endsAt)
}

// free ends the reservation. The caller holds the store's lock.
func (p *Place[S]) free() {
	p.store.reserved--

	if p.takesPlace {
		delete(p.store.taken, p.replaces)
	}
}

// full removes the sessions that ended before it answers.
func (s *Store[S]) full() bool {
	if len(s.sessions)+s.reserved < s.limit {
		return false
	}

	now := s.now()
	for id, session := range s.sessions {
		if !now.Before(session.endsAt) {
			delete(s.sessions, id)
		}
	}

	return len(s.sessions)+s.reserved >= s.limit
}

// Start ends the session that the place replaces, and returns the ID of a new session in the place. The place is then
// used.
func (p *Place[S]) Start(subject S) string {
	id := newID()

	p.once.Do(func() {
		s := p.store
		s.mu.Lock()
		defer s.mu.Unlock()

		p.free()
		delete(s.sessions, p.replaces)
		s.sessions[id] = session[S]{subject: subject, endsAt: s.now().Add(s.lifetime)}
	})

	return id
}

// Release gives the place back and keeps the session that the place replaces, when no session started in it. A release
// after Start does nothing.
func (p *Place[S]) Release() {
	p.once.Do(func() {
		p.store.mu.Lock()
		defer p.store.mu.Unlock()

		p.free()
	})
}

func (s *Store[S]) Subject(id string) (S, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.valid(id) {
		var none S
		return none, false
	}

	return s.sessions[id].subject, true
}

func (s *Store[S]) End(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, id)
}

func (s *Store[S]) EndAllOf(subject S) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, session := range s.sessions {
		if session.subject == subject {
			delete(s.sessions, id)
		}
	}
}

func newID() string {
	// Read returns no error: the Go runtime stops the process when the system has no random source.
	raw := make([]byte, idBytes)
	_, _ = rand.Read(raw)

	return base64.RawURLEncoding.EncodeToString(raw)
}
