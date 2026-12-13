-- +goose Up
-- The mock CDR intermediate's revocations: a record of the CA, not a participant event. The serial number is
-- hexadecimal, and the subject is in the RFC 4514 format.
CREATE TABLE cdr_revocations (
    serial text PRIMARY KEY,
    subject text NOT NULL,
    thumbprint text NOT NULL,
    revoked_at timestamptz NOT NULL,
    reason smallint NOT NULL
);

-- The mock CDR intermediate's newest CRL. The table has at most one row.
CREATE TABLE cdr_crl (
    one_row boolean PRIMARY KEY DEFAULT true CHECK (one_row),
    crl_number bigint NOT NULL,
    this_update timestamptz NOT NULL,
    next_update timestamptz NOT NULL,
    crl bytea NOT NULL
);
