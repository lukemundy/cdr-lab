package consentstore

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

func (s Store) ConsentRecords(ctx context.Context, memberID int64) ([]app.ConsentRecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text, bank_brand_id, given_at, sharing_days, consent_version, transactions_shared,
			authorised_at, expires_at, not_authorised_at, expired_at, withdrawn_at, data_deleted_at,
			needs_attention_at IS NOT NULL, collection_ended_at, first_collected_at, last_collected_at,
			collection_count
		FROM consents WHERE member_id = $1 ORDER BY given_at DESC, consent_id`,
		memberID,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[app.ConsentRecord])
}
