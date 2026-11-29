// Package jtistore keeps the IDs of the JWTs and SSAs that the data holder accepted, so that it accepts each one time.
package jtistore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
	"github.com/lukemundy/cdr-lab/pkg/authserver/jtistore"
	"github.com/lukemundy/cdr-lab/services/dataholder/internal/app"
)

// retention is longer than a request object of 60 minutes, the longest JWT that the data holder accepts, plus the
// leeway.
const retention = 2 * time.Hour

// Store keeps the JWT IDs of SSAs separate from those of other JWTs, because a different issuer gives them.
type Store struct {
	jwts *jtistore.Store
	ssas *jtistore.Store
}

var _ app.JTIStore = (*Store)(nil)

func New(pool *pgxpool.Pool) *Store {
	return &Store{
		jwts: jtistore.New(pool, "consumed_jtis", retention),
		ssas: jtistore.New(pool, "consumed_ssa_jtis", 0),
	}
}

func (s *Store) Consume(ctx context.Context, jti string) error {
	return appError(s.jwts.Consume(ctx, jti))
}

// ConsumeSSA keeps the JWT ID also at expiresAt, which is the last time at which the data holder accepts the SSA.
func (s *Store) ConsumeSSA(ctx context.Context, jti string, expiresAt time.Time) error {
	return appError(s.ssas.ConsumeUntil(ctx, jti, expiresAt))
}

func appError(err error) error {
	if errors.Is(err, authserver.ErrJTIUsed) {
		return app.ErrJTIUsed
	}

	return err
}

// AuthServer gives the authorisation server the same store, so that a JWT ID is used one time across all endpoints.
type AuthServer struct {
	Store *Store
}

var _ authserver.JTIStore = AuthServer{}

func (a AuthServer) Consume(ctx context.Context, jti string) error {
	return a.Store.jwts.Consume(ctx, jti)
}
