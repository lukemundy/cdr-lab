// Package consentstore keeps the read model of the consents, the authorisation flows and the tokens of each connection
// in PostgreSQL.
package consentstore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

var (
	_ app.FlowStore        = Store{}
	_ app.TokenStore       = Store{}
	_ app.ConnectionReader = Store{}
	_ app.ConsentEndStore  = Store{}
)

func Projections() []eventstore.Projection {
	return []eventstore.Projection{{StreamType: app.ConsentType.StreamType, Project: project}}
}

// project takes the time of each fact from the time when the store recorded its event.
func project(ctx context.Context, tx pgx.Tx, consentID string, recorded []eventsourcing.RecordedEvent) error {
	state, _, err := app.ConsentType.Fold(consentID, recorded)
	if err != nil || !state.Given {
		return err
	}

	var authorisedAt, expiresAt, expiredAt, deletedAt *time.Time

	for _, r := range recorded {
		switch r.EventType {
		case "AuthorisationGranted":
			authorisedAt, expiresAt = &r.RecordedAt, &state.ExpiresAt
		case "ConsentExpired":
			expiredAt = &state.ExpiresAt
		case "ConsentDataDeleted":
			deletedAt = &r.RecordedAt
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO consents (consent_id, member_id, bank_brand_id, given_at, authorised_at, expires_at, failure,
			expired_at, data_deleted_at)
		VALUES ($1, $2, $3, $4, $5, $6, nullif($7, ''), $8, $9)
		ON CONFLICT (consent_id) DO UPDATE SET
			authorised_at = excluded.authorised_at, expires_at = excluded.expires_at, failure = excluded.failure,
			expired_at = excluded.expired_at, data_deleted_at = excluded.data_deleted_at`,
		consentID, state.MemberID, state.Choices.BankBrandID, recorded[0].RecordedAt, authorisedAt, expiresAt,
		state.ErrorCode, expiredAt, deletedAt,
	)

	return err
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) Store {
	return Store{pool: pool}
}

func (s Store) RecordFlow(ctx context.Context, r app.FlowRecord) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO authorisation_flows (consent_id, member_id, client_ip, scopes, sharing_days, started_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		r.ConsentID, r.MemberID, r.ClientIP, r.Scopes, r.SharingDays, r.StartedAt,
	)

	return err
}

func (s Store) SaveFlowSecrets(ctx context.Context, consentID string, f app.FlowSecrets) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE authorisation_flows SET session_hash = $2, state_hash = $3, nonce = $4, code_verifier = $5,
			issuer = $6, client_id = $7
		WHERE consent_id = $1 AND ended_at IS NULL`,
		consentID, f.SessionHash, f.StateHash, f.Nonce, f.CodeVerifier, f.Issuer, f.ClientID,
	)
	if err == nil && tag.RowsAffected() != 1 {
		return errors.New("the consent has no open flow")
	}

	return err
}

func (s Store) OpenFlow(ctx context.Context, stateHash []byte) (app.Flow, bool, error) {
	var f app.Flow

	err := s.pool.QueryRow(ctx, `
		SELECT consent_id, member_id, client_ip, scopes, sharing_days, started_at, session_hash, state_hash, nonce,
			code_verifier, issuer, client_id
		FROM authorisation_flows WHERE state_hash = $1 AND ended_at IS NULL`, stateHash,
	).Scan(
		&f.ConsentID, &f.MemberID, &f.ClientIP, &f.Scopes, &f.SharingDays, &f.StartedAt, &f.SessionHash, &f.StateHash,
		&f.Nonce, &f.CodeVerifier, &f.Issuer, &f.ClientID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.Flow{}, false, nil
	}

	if err != nil {
		return app.Flow{}, false, err
	}

	return f, true, nil
}

func (s Store) EndFlow(ctx context.Context, consentID string, at time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE authorisation_flows SET ended_at = $2, session_hash = NULL, state_hash = NULL, nonce = NULL,
			code_verifier = NULL
		WHERE consent_id = $1 AND ended_at IS NULL`, consentID, at,
	)
	if err != nil {
		return false, err
	}

	return tag.RowsAffected() == 1, nil
}

func (s Store) SaveTokens(ctx context.Context, consentID string, t app.ConnectionTokens) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO connection_tokens (consent_id, cdr_arrangement_id, access_token, access_token_expires_at,
			refresh_token, refresh_token_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		consentID, t.CDRArrangementID, t.AccessToken, t.AccessTokenExpiresAt, t.RefreshToken, t.RefreshTokenExpiresAt,
	)

	return err
}

func (s Store) Connections(ctx context.Context, memberID int64) ([]app.Connection, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text, bank_brand_id, authorised_at FROM consents
		WHERE member_id = $1 AND authorised_at IS NOT NULL AND expired_at IS NULL ORDER BY authorised_at DESC`,
		memberID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[app.Connection])
}

func (s Store) OpenFlowsStartedBefore(ctx context.Context, before time.Time) ([]app.OpenFlow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text, started_at FROM authorisation_flows WHERE ended_at IS NULL AND started_at < $1
		ORDER BY started_at`, before,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[app.OpenFlow])
}

func (s Store) ConsentsToEnd(ctx context.Context, at time.Time) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text FROM consents WHERE expires_at <= $1 AND data_deleted_at IS NULL
		ORDER BY expires_at`, at,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s Store) DeleteTokens(ctx context.Context, consentID string) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM connection_tokens WHERE consent_id = $1", consentID)

	return err
}
