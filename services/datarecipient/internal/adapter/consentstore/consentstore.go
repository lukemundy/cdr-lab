// Package consentstore keeps the read model of the consents, the authorisation flows and the tokens of each connection
// in PostgreSQL.
package consentstore

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/lukemundy/cdr-lab/pkg/cdrclient"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing"
	"github.com/lukemundy/cdr-lab/pkg/eventsourcing/eventstore"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

var (
	_ app.FlowStore            = Store{}
	_ app.TokenStore           = Store{}
	_ app.ConnectionReader     = Store{}
	_ app.ConsentEndStore      = Store{}
	_ app.ConnectionTokenStore = Store{}
	_ app.CollectedDataStore   = Store{}
	_ app.ScheduleStore        = Store{}
	_ app.NoticeStore          = Store{}
	_ app.NotificationStore    = Store{}
)

// FirstRuns inserts the job of the first collection run of a connection. customer is nil for a connection with no
// record of its flow.
type FirstRuns interface {
	InsertFirstRunTx(ctx context.Context, tx pgx.Tx, consentID string, customer *cdrclient.CustomerPresent) error
}

func Projections(firstRuns FirstRuns) []eventstore.Projection {
	return []eventstore.Projection{{StreamType: app.ConsentType.StreamType, Project: projection{firstRuns}.project}}
}

type projection struct {
	firstRuns FirstRuns
}

// project takes the time of each fact from the time when the store recorded its event.
func (p projection) project(
	ctx context.Context, tx pgx.Tx, consentID string, recorded []eventsourcing.RecordedEvent,
) error {
	state, _, err := app.ConsentType.Fold(consentID, recorded)
	if err != nil || !state.Given {
		return err
	}

	var (
		authorisedAt, expiresAt, expiredAt, deletedAt, attentionAt, withdrawnAt, notAuthorisedAt *time.Time
		method                                                                                   string
	)

	for _, r := range recorded {
		switch r.EventType {
		case "AuthorisationGranted":
			authorisedAt, expiresAt = &r.RecordedAt, &state.ExpiresAt
		case "AuthorisationNotGranted":
			notAuthorisedAt = flowEndTime(r)
		case "ConsentExpired":
			expiredAt = &state.ExpiresAt
		case "ConsentDataDeleted":
			deletedAt = &r.RecordedAt
		case "ConsentWithdrawn":
			withdrawnAt, method = &state.WithdrawnAt, string(withdrawalMethod(r))
		case "CollectionFailed":
			if attentionAt == nil && endsArrangement(r) {
				attentionAt = &r.RecordedAt
			}
		}
	}

	runs := state.Collection

	if _, err := tx.Exec(ctx, `
		INSERT INTO consents (consent_id, member_id, bank_brand_id, given_at, authorised_at, expires_at, failure,
			expired_at, data_deleted_at, last_collected_at, needs_attention_at, last_run_at, last_run_failed,
			last_scheduled_at, transactions_shared, replaces_consent_id, withdrawn_at, withdrawal_method, sharing_days,
			consent_version, not_authorised_at, first_collected_at, collection_count, cdr_arrangement_id,
			collection_ended_at, notification_due, ninety_day_from)
		VALUES ($1, $2, $3, $4, $5, $6, nullif($7, ''), $8, $9, $10, $11, $12, $13, $14, $15, nullif($16, '')::uuid,
			$17, nullif($18, ''), $19, $20, $21, $22, $23, nullif($24, ''), $25, $26, $27)
		ON CONFLICT (consent_id) DO UPDATE SET
			authorised_at = excluded.authorised_at, expires_at = excluded.expires_at, failure = excluded.failure,
			expired_at = excluded.expired_at, data_deleted_at = excluded.data_deleted_at,
			last_collected_at = excluded.last_collected_at, needs_attention_at = excluded.needs_attention_at,
			last_run_at = excluded.last_run_at, last_run_failed = excluded.last_run_failed,
			last_scheduled_at = excluded.last_scheduled_at, withdrawn_at = excluded.withdrawn_at,
			withdrawal_method = excluded.withdrawal_method, not_authorised_at = excluded.not_authorised_at,
			first_collected_at = excluded.first_collected_at, collection_count = excluded.collection_count,
			cdr_arrangement_id = excluded.cdr_arrangement_id, collection_ended_at = excluded.collection_ended_at,
			notification_due = excluded.notification_due, ninety_day_from = excluded.ninety_day_from`,
		consentID, state.MemberID, state.Choices.BankBrandID, recorded[0].RecordedAt, authorisedAt, expiresAt,
		state.ErrorCode, expiredAt, deletedAt, nullTime(runs.LastSuccessEnded), attentionAt,
		nullTime(runs.LastRunEnded), runs.LastRunFailed, nullTime(runs.LastScheduledStarted),
		state.Choices.SharesTransactions(), state.Replaces, withdrawnAt, method, state.Choices.SharingDays,
		state.Choices.ConsentVersion, notAuthorisedAt, nullTime(runs.FirstSuccessEnded), runs.Successes,
		state.CDRArrangementID, nullTime(state.CollectionEndedAt), len(state.DueNotifications()) > 0,
		ninetyDayFrom(state, recorded[0].RecordedAt),
	); err != nil {
		return err
	}

	// A connection with no recorded run needs its first run (DR-0916). The job is unique, so a later append before
	// the end of the run inserts no second run.
	if !state.Collectable(recorded[len(recorded)-1].RecordedAt) || state.Collection.Runs > 0 {
		return nil
	}

	return p.insertFirstRun(ctx, tx, consentID)
}

// insertFirstRun gives the run the headers of the member from the record of the flow.
func (p projection) insertFirstRun(ctx context.Context, tx pgx.Tx, consentID string) error {
	var customer cdrclient.CustomerPresent

	err := tx.QueryRow(ctx, `
		SELECT client_ip, user_agent, accept, accept_language FROM authorisation_flows WHERE consent_id = $1`,
		consentID,
	).Scan(&customer.IPAddress, &customer.UserAgent, &customer.Accept, &customer.AcceptLanguage)
	if errors.Is(err, pgx.ErrNoRows) {
		return p.firstRuns.InsertFirstRunTx(ctx, tx, consentID, nil)
	}

	if err != nil {
		return err
	}

	return p.firstRuns.InsertFirstRunTx(ctx, tx, consentID, &customer)
}

func withdrawalMethod(r eventsourcing.RecordedEvent) domain.WithdrawalMethod {
	event, err := app.ConsentType.Codec.Decode(r.EventData)
	withdrawn, ok := event.(domain.ConsentWithdrawn)

	if err != nil || !ok {
		return ""
	}

	return withdrawn.Method
}

// flowEndTime is the end of a flow that expired from the event, or the time of the record.
func flowEndTime(r eventsourcing.RecordedEvent) *time.Time {
	event, err := app.ConsentType.Codec.Decode(r.EventData)
	if notGranted, ok := event.(domain.AuthorisationNotGranted); err == nil && ok && !notGranted.EndedAt.IsZero() {
		return &notGranted.EndedAt
	}

	return &r.RecordedAt
}

func endsArrangement(r eventsourcing.RecordedEvent) bool {
	event, err := app.ConsentType.Codec.Decode(r.EventData)
	failed, ok := event.(domain.CollectionFailed)

	return err == nil && ok && failed.Reason == domain.ArrangementEnded
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) Store {
	return Store{pool: pool}
}

func (s Store) RecordFlow(ctx context.Context, r app.FlowRecord) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO authorisation_flows (consent_id, member_id, client_ip, user_agent, accept, accept_language, scopes,
			sharing_days, started_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		r.ConsentID, r.MemberID, r.Customer.IPAddress, r.Customer.UserAgent, r.Customer.Accept,
		r.Customer.AcceptLanguage, r.Scopes, r.SharingDays, r.StartedAt,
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
		SELECT consent_id, member_id, client_ip, user_agent, accept, accept_language, scopes, sharing_days, started_at,
			session_hash, state_hash, nonce, code_verifier, issuer, client_id
		FROM authorisation_flows WHERE state_hash = $1 AND ended_at IS NULL`, stateHash,
	).Scan(
		&f.ConsentID, &f.MemberID, &f.Customer.IPAddress, &f.Customer.UserAgent, &f.Customer.Accept,
		&f.Customer.AcceptLanguage, &f.Scopes, &f.SharingDays, &f.StartedAt, &f.SessionHash, &f.StateHash,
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

func (s Store) CurrentConnections(ctx context.Context, at time.Time) ([]app.ScheduledConnection, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text, last_scheduled_at FROM consents
		WHERE authorised_at IS NOT NULL AND expires_at > $1 AND expired_at IS NULL AND needs_attention_at IS NULL
			AND withdrawn_at IS NULL AND collection_ended_at IS NULL
		ORDER BY consent_id`, at,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[app.ScheduledConnection])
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
		SELECT consent_id::text FROM consents
		WHERE expires_at <= $1 AND data_deleted_at IS NULL AND withdrawn_at IS NULL
		ORDER BY expires_at`, at,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// DeleteConnectionData deletes the transactions with their accounts.
func (s Store) DeleteConnectionData(ctx context.Context, consentID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM collected_accounts WHERE consent_id = $1", consentID); err != nil {
			return err
		}

		_, err := tx.Exec(ctx, "DELETE FROM connection_tokens WHERE consent_id = $1", consentID)

		return err
	})
}

func (s Store) Tokens(ctx context.Context, consentID string) (app.ConnectionTokens, error) {
	var t app.ConnectionTokens

	err := s.pool.QueryRow(ctx, `
		SELECT cdr_arrangement_id, access_token, access_token_expires_at, refresh_token, refresh_token_expires_at
		FROM connection_tokens WHERE consent_id = $1`, consentID,
	).Scan(&t.CDRArrangementID, &t.AccessToken, &t.AccessTokenExpiresAt, &t.RefreshToken, &t.RefreshTokenExpiresAt)

	return t, err
}

func (s Store) UpdateAccessToken(ctx context.Context, consentID string, t app.ConnectionTokens) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE connection_tokens SET access_token = $2, access_token_expires_at = $3, refresh_token = $4
		WHERE consent_id = $1`, consentID, t.AccessToken, t.AccessTokenExpiresAt, t.RefreshToken,
	)
	if err == nil && tag.RowsAffected() != 1 {
		return errors.New("the consent has no tokens")
	}

	return err
}

func (s Store) WithReplacement(ctx context.Context, consentID string, data domain.CollectedData) context.Context {
	return eventstore.WithWrite(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return replace(ctx, tx, consentID, data)
	})
}

// Withdrawals gives each withdrawn authorised consent with data not deleted, and the first authorised consent for a
// connection that two new connections replace before the record of its withdrawal.
func (s Store) Withdrawals(ctx context.Context) ([]app.Withdrawal, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT consent_id::text, withdrawn_at, '' FROM consents
		WHERE withdrawn_at IS NOT NULL AND authorised_at IS NOT NULL AND data_deleted_at IS NULL
		UNION ALL
		(SELECT DISTINCT ON (o.consent_id) o.consent_id::text, n.authorised_at, n.consent_id::text
		FROM consents n JOIN consents o ON o.consent_id = n.replaces_consent_id
		WHERE n.authorised_at IS NOT NULL AND o.withdrawn_at IS NULL AND o.expired_at IS NULL
			AND o.data_deleted_at IS NULL
		ORDER BY o.consent_id, n.authorised_at)`,
	)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[app.Withdrawal])
}

// ConsentOfArrangement gives the newest consent when the bank gave the arrangement ID to more than one consent.
func (s Store) ConsentOfArrangement(ctx context.Context, bankBrandID, arrangementID string) (string, bool, error) {
	var consentID string

	err := s.pool.QueryRow(ctx, `
		SELECT consent_id::text FROM consents WHERE bank_brand_id = $1 AND cdr_arrangement_id = $2
		ORDER BY authorised_at DESC LIMIT 1`, bankBrandID, arrangementID,
	).Scan(&consentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}

	if err != nil {
		return "", false, err
	}

	return consentID, true, nil
}

func (s Store) DeleteTokensOfEndedCollections(ctx context.Context) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM connection_tokens t USING consents c
		WHERE c.consent_id = t.consent_id AND c.collection_ended_at IS NOT NULL`,
	)
	if err != nil {
		return 0, err
	}

	return int(tag.RowsAffected()), nil
}
