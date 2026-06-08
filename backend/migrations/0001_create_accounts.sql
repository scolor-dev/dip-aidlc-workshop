-- Account: shared login account for both students and companies.
-- See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §1

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE accounts (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_type  TEXT NOT NULL CHECK (account_type IN ('student', 'company')),
    email         TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Email uniqueness across all accounts (business-rules.md §6 common validations)
CREATE UNIQUE INDEX idx_accounts_email ON accounts (lower(email));
