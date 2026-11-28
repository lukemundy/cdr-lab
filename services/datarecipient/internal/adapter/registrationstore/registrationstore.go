// Package registrationstore keeps the registration of the software product at each bank in PostgreSQL.
package registrationstore

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

var _ app.RegistrationStore = (*Store)(nil)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Registration(ctx context.Context, bankBrandID string) (string, bool, error) {
	var clientID string

	err := s.pool.QueryRow(ctx, "SELECT client_id FROM registrations WHERE bank_brand_id = $1", bankBrandID).
		Scan(&clientID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}

	if err != nil {
		return "", false, err
	}

	return clientID, true, nil
}

func (s *Store) SaveRegistration(ctx context.Context, bankBrandID, clientID string) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO registrations (bank_brand_id, client_id) VALUES ($1, $2)", bankBrandID, clientID)

	return err
}
