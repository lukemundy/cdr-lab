// Package jtistore stores the JWT IDs that a service accepted in a PostgreSQL table, so that the service accepts each
// JWT ID once, even after a restart.
//
// The service's migrations create the table:
//
//	CREATE TABLE <table> (jti text PRIMARY KEY, keep_until timestamptz NOT NULL);
//	CREATE INDEX <table>_keep_until_idx ON <table> (keep_until);
package jtistore

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/authserver"
)

var _ authserver.JTIStore = (*Store)(nil)

type Store struct {
	pool      *pgxpool.Pool
	table     string
	retention time.Duration
}

func New(pool *pgxpool.Pool, table string, retention time.Duration) *Store {
	return &Store{pool: pool, table: pgx.Identifier{table}.Sanitize(), retention: retention}
}

// Consume returns authserver.ErrJTIUsed when the table has the JWT ID. It keeps the JWT ID for the retention period.
func (s *Store) Consume(ctx context.Context, jti string) error {
	return s.ConsumeUntil(ctx, jti, time.Now().Add(s.retention))
}

// ConsumeUntil deletes the JWT IDs that the store no longer needs before the insert, so that the table stays small.
func (s *Store) ConsumeUntil(ctx context.Context, jti string, keepUntil time.Time) error {
	if _, err := s.pool.Exec(ctx, "DELETE FROM "+s.table+" WHERE keep_until < now()"); err != nil {
		return fmt.Errorf("jtistore: delete the old JWT IDs: %w", err)
	}

	tag, err := s.pool.Exec(
		ctx, "INSERT INTO "+s.table+" (jti, keep_until) VALUES ($1, $2) ON CONFLICT DO NOTHING", jti, keepUntil,
	)
	if err != nil {
		return fmt.Errorf("jtistore: insert the JWT ID: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return authserver.ErrJTIUsed
	}

	return nil
}
