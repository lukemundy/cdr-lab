// Package websession keeps the sessions of a lab web UI with a sign-in in the memory of the process, and joins them
// to a session cookie.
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

// ErrNoPlace is the error of a reservation in a full store.
var ErrNoPlace = errors.New("the store has the maximum number of sessions")

type session[S comparable] struct {
	subject S
	endsAt  time.Time
}

// Store keeps the sessions in memory, so it is for one instance and loses them at a restart. A full store refuses a
// new session, so that many sign-ins cannot end the sessions of other users. S is the subject of a session, for
// example a customer number.
type Store[S comparable] struct {
	mu       sync.Mutex
	sessions map[string]session[S]
	// reserved is the number of places that a sign-in or a sign-up holds before its session starts.
	reserved int
	// taken has each session whose place a reservation of a full store holds.
	taken    map[string]bool
	limit    int
	lifetime time.Duration
	now      func() time.Time
}

// NewStore gives a store of at most limit sessions that did not end. Each session ends lifetime after its start.
func NewStore[S comparable](limit int, lifetime time.Duration, now func() time.Time) *Store[S] {
	return &Store[S]{
		sessions: map[string]session[S]{}, taken: map[string]bool{}, limit: limit, lifetime: lifetime, now: now,
	}
}

// Place is a reserved place in the store. A sign-up reserves it before it creates its subject, so that a full store
// creates no subject.
type Place[S comparable] struct {
	store *Store[S]
	// replaces is the session of the request, which ends when the new session starts.
	replaces string
	// takesPlace is true when the place is the place of replaces in a full store.
	takesPlace bool
	once       sync.Once
}

// Reserve gives ErrNoPlace when the store is full. The valid session current ends when the new session starts, so a
// full store gives its place to one reservation.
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

// free ends the reservation. The caller holds the lock of the store.
func (p *Place[S]) free() {
	p.store.reserved--

	if p.takesPlace {
		delete(p.store.taken, p.replaces)
	}
}

// full removes the sessions that ended before it gives its answer.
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

// Start ends the session that the place replaces, and gives the ID of a new session in the place. The place is then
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

// Release gives the place back and keeps the session that the place replaces, when no session started in it. A
// release after Start does nothing.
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
	// Read gives no error: the Go runtime stops the process when the system has no random source.
	raw := make([]byte, idBytes)
	_, _ = rand.Read(raw)

	return base64.RawURLEncoding.EncodeToString(raw)
}
