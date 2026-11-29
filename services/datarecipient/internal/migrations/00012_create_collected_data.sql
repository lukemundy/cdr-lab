-- +goose Up
-- The time of the last sign-in is the x-fapi-auth-date of each call of a collection run.
ALTER TABLE members ADD COLUMN last_signed_in_at timestamptz;

-- The headers of the member that the first collection run sends as x-cds-client-headers.
ALTER TABLE authorisation_flows
  ADD COLUMN user_agent text NOT NULL DEFAULT '',
  ADD COLUMN accept text NOT NULL DEFAULT '',
  ADD COLUMN accept_language text NOT NULL DEFAULT '';

-- The collection runs in the read model of the consents.
ALTER TABLE consents
  ADD COLUMN last_collected_at timestamptz,
  ADD COLUMN needs_attention_at timestamptz;

-- The collected data of each consent. Only the event of a successful run changes it, in the append transaction.
-- account_id is the ID of the data recipient for an account, so that the API does not show the ID of the bank.
CREATE TABLE collected_accounts (
  account_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  consent_id uuid NOT NULL,
  bank_account_id text NOT NULL,
  display_name text NOT NULL,
  product_category text NOT NULL,
  -- The balance columns are null when the bank gave no balance for the account.
  current_balance numeric,
  available_balance numeric,
  currency text,
  CONSTRAINT collected_accounts_bank_account_key UNIQUE (consent_id, bank_account_id)
);

CREATE TABLE collected_transactions (
  account_id uuid NOT NULL REFERENCES collected_accounts (account_id) ON DELETE CASCADE,
  transaction_id text,
  status text NOT NULL,
  description text NOT NULL,
  amount numeric NOT NULL,
  currency text NOT NULL,
  posting_date_time timestamptz,
  execution_date_time timestamptz,
  effective_time timestamptz NOT NULL
);

CREATE INDEX collected_transactions_account_time ON collected_transactions (account_id, effective_time DESC);
