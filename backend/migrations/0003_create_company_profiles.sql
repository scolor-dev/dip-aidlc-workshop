-- CompanyProfile: a company's business description, culture and size.
-- See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §3

CREATE TABLE company_profiles (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id            UUID NOT NULL UNIQUE REFERENCES accounts (id),
    company_name          TEXT NOT NULL,
    business_description  TEXT NOT NULL DEFAULT '',
    culture               TEXT NOT NULL DEFAULT '',
    size                  TEXT NOT NULL DEFAULT '',
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_company_profiles_account_id ON company_profiles (account_id);
