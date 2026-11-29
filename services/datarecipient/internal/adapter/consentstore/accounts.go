package consentstore

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/app"
)

// currentOfMember is the access check of each read of the collected data: a current connection of the member $1 at
// the time $2. A replaced connection and a consent past its expiry time are not current, also before the record of
// the withdrawal or the expiry (services/datarecipient/design/accounts-and-transactions.md, DR-1105, DR-1249).
const currentOfMember = `c.member_id = $1 AND c.authorised_at IS NOT NULL AND c.expires_at > $2
	AND c.expired_at IS NULL
	AND c.data_deleted_at IS NULL AND c.withdrawn_at IS NULL AND NOT EXISTS (
		SELECT 1 FROM consents n WHERE n.replaces_consent_id = c.consent_id AND n.authorised_at IS NOT NULL)`

func (s Store) Connections(ctx context.Context, memberID int64, at time.Time) ([]app.Connection, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.consent_id::text, c.bank_brand_id, c.authorised_at, c.expires_at, c.last_collected_at,
			c.last_run_at, c.needs_attention_at IS NOT NULL, c.collection_ended_at IS NOT NULL, c.last_run_failed,
			c.transactions_shared
		FROM consents c
		WHERE `+currentOfMember+` ORDER BY c.authorised_at DESC`,
		memberID, at,
	)
	if err != nil {
		return nil, err
	}

	connections, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Connection, error) {
		var c app.Connection

		err := row.Scan(&c.ConsentID, &c.BankBrandID, &c.AuthorisedAt, &c.ExpiresAt, &c.LastCollectedAt,
			&c.LastRunAt, &c.NeedsAttention, &c.EndedByBank, &c.LastRunFailed, &c.TransactionsShared)
		c.Collecting = c.LastRunAt == nil && !c.EndedByBank

		return c, err
	})
	if err != nil {
		return nil, err
	}

	accounts, err := s.accountsOf(ctx, memberID, at)
	if err != nil {
		return nil, err
	}

	for i := range connections {
		connections[i].Accounts = accounts[connections[i].ConsentID]
	}

	return connections, nil
}

const accountColumns = `a.account_id::text, a.consent_id::text, a.display_name, a.product_category,
	a.current_balance::text, a.available_balance::text, a.currency`

// accountsOf gives the accounts of the current connections of the member by consent ID, in the sequence of their
// names.
func (s Store) accountsOf(
	ctx context.Context, memberID int64, at time.Time,
) (map[string][]app.CollectedAccount, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+accountColumns+`
		FROM collected_accounts a JOIN consents c USING (consent_id)
		WHERE `+currentOfMember+` ORDER BY a.display_name, a.bank_account_id`,
		memberID, at,
	)
	if err != nil {
		return nil, err
	}

	accounts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[app.CollectedAccount])
	if err != nil {
		return nil, err
	}

	byConsent := map[string][]app.CollectedAccount{}
	for _, a := range accounts {
		byConsent[a.ConsentID] = append(byConsent[a.ConsentID], a)
	}

	return byConsent, nil
}

func (s Store) Account(
	ctx context.Context, memberID int64, at time.Time, accountID string,
) (app.CollectedAccount, bool, error) {
	if !isAccountID(accountID) {
		return app.CollectedAccount{}, false, nil
	}

	rows, err := s.pool.Query(ctx, `
		SELECT `+accountColumns+`
		FROM collected_accounts a JOIN consents c USING (consent_id)
		WHERE `+currentOfMember+` AND a.account_id = $3`,
		memberID, at, accountID,
	)
	if err != nil {
		return app.CollectedAccount{}, false, err
	}

	account, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[app.CollectedAccount])
	if errors.Is(err, pgx.ErrNoRows) {
		return app.CollectedAccount{}, false, nil
	}

	return account, err == nil, err
}

// Transactions has a sequence for transactions with the same effective time, so that each page is the same.
func (s Store) Transactions(
	ctx context.Context, memberID int64, at time.Time, accountID string, page app.PageRequest,
) (app.TransactionPage, error) {
	if !isAccountID(accountID) {
		return app.TransactionPage{}, nil
	}

	const ofAccount = `
		FROM collected_transactions t JOIN collected_accounts a USING (account_id) JOIN consents c USING (consent_id)
		WHERE ` + currentOfMember + ` AND t.account_id = $3`

	var result app.TransactionPage

	if err := s.pool.QueryRow(ctx, "SELECT count(*)"+ofAccount, memberID, at, accountID).
		Scan(&result.TotalRecords); err != nil {
		return app.TransactionPage{}, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT t.effective_time, t.description, t.amount::text, t.currency, t.status = 'PENDING'`+ofAccount+`
		ORDER BY t.effective_time DESC, t.transaction_id, t.description, t.amount
		LIMIT $4 OFFSET $5`,
		memberID, at, accountID, page.Size, page.Offset(),
	)
	if err != nil {
		return app.TransactionPage{}, err
	}

	result.Transactions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[app.CollectedTransaction])

	return result, err
}

// isAccountID is false for a value that is not a UUID, for example an account ID of a bank.
func isAccountID(value string) bool {
	return uuid.Validate(value) == nil
}
