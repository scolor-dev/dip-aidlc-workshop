-- StudentProfile: a student's self-introduction, skills and desired conditions.
-- See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §2

CREATE TABLE student_profiles (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id          UUID NOT NULL UNIQUE REFERENCES accounts (id),
    basic_info          JSONB NOT NULL DEFAULT '{}'::jsonb,
    self_introduction   TEXT NOT NULL DEFAULT '',
    skills              TEXT[] NOT NULL DEFAULT '{}',
    desired_conditions  JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_student_profiles_account_id ON student_profiles (account_id);
