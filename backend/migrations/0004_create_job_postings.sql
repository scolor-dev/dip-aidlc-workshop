-- JobPosting: a job listing owned by a company, searchable by students.
-- See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §4

CREATE TABLE job_postings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID NOT NULL REFERENCES company_profiles (id),
    job_type    TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    conditions  JSONB NOT NULL DEFAULT '{}'::jsonb,
    location    TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL CHECK (status IN ('open', 'closed')) DEFAULT 'open',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Supports "search results are always a subset of open postings" (Search invariant)
-- and listing a company's own postings.
CREATE INDEX idx_job_postings_company_id ON job_postings (company_id);
CREATE INDEX idx_job_postings_status ON job_postings (status);
