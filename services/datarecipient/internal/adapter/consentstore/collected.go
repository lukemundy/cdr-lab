package consentstore

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lukemundy/cdr-lab/services/datarecipient/internal/domain"
)

// replace makes the stored accounts and balances those of the run, and replaces the transactions of each account in
// the window of the run (services/datarecipient/design/data-collection.md, DR-1017 and DR-1018).
func replace(ctx context.Context, tx pgx.Tx, consentID string, data domain.CollectedData) error {
	bankIDs := make([]string, 0, len(data.Accounts))
	for _, a := range data.Accounts {
		bankIDs = append(bankIDs, a.BankAccountID)
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM collected_accounts WHERE consent_id = $1 AND NOT (bank_account_id = ANY ($2))`,
		consentID, bankIDs,
	); err != nil {
		return err
	}

	balances := map[string]domain.Balance{}
	for _, b := range data.Balances {
		balances[b.BankAccountID] = b
	}

	accountIDs := map[string]string{}

	for _, a := range data.Accounts {
		b := balances[a.BankAccountID]

		var accountID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO collected_accounts (consent_id, bank_account_id, display_name, product_category,
				current_balance, available_balance, currency)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (consent_id, bank_account_id) DO UPDATE SET
				display_name = excluded.display_name, product_category = excluded.product_category,
				current_balance = excluded.current_balance, available_balance = excluded.available_balance,
				currency = excluded.currency
			RETURNING account_id::text`,
			consentID, a.BankAccountID, a.DisplayName, a.ProductCategory, nullString(b.CurrentBalance),
			nullString(b.AvailableBalance), nullString(b.Currency),
		).Scan(&accountID); err != nil {
			return err
		}

		accountIDs[a.BankAccountID] = accountID

		if _, err := tx.Exec(ctx, `
			DELETE FROM collected_transactions
			WHERE account_id = $1 AND ($2::timestamptz IS NULL OR effective_time >= $2)`,
			accountID, nullTime(data.WindowStart),
		); err != nil {
			return err
		}
	}

	rows := make([][]any, 0, len(data.Transactions))
	for _, t := range data.Transactions {
		rows = append(rows, []any{
			accountIDs[t.BankAccountID], nullString(t.TransactionID), t.Status, t.Description,
			t.Amount, t.Currency, nullTime(t.PostingDateTime), nullTime(t.ExecutionDateTime), t.EffectiveTime(),
		})
	}

	_, err := tx.CopyFrom(ctx, pgx.Identifier{"collected_transactions"}, []string{
		"account_id", "transaction_id", "status", "description", "amount", "currency", "posting_date_time",
		"execution_date_time", "effective_time",
	}, pgx.CopyFromRows(rows))

	return err
}

// nullString is null for an empty value, for example the balance of an account that the bank gave no balance for.
func nullString(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}

	return &t
}
