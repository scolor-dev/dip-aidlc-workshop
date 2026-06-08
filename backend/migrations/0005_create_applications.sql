-- Application: a student's application to a job posting, plus its status
-- change history. See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §5
-- and business-rules.md (duplicate-application prevention, status lifecycle).

CREATE TABLE applications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id  UUID NOT NULL REFERENCES student_profiles (id),
    job_id      UUID NOT NULL REFERENCES job_postings (id),
    status      TEXT NOT NULL CHECK (status IN ('applied', 'in_review', 'offered', 'rejected', 'withdrawn')) DEFAULT 'applied',
    applied_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Enforces the duplicate-application prevention invariant: at most one
    -- application per (student, job) pair may ever exist.
    CONSTRAINT uq_applications_student_job UNIQUE (student_id, job_id)
);

CREATE INDEX idx_applications_student_id ON applications (student_id);
CREATE INDEX idx_applications_job_id ON applications (job_id);

CREATE TABLE status_change_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id  UUID NOT NULL REFERENCES applications (id),
    from_status     TEXT NOT NULL,
    to_status       TEXT NOT NULL,
    changed_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    changed_by      TEXT NOT NULL CHECK (changed_by IN ('company', 'student'))
);

CREATE INDEX idx_status_change_records_application_id ON status_change_records (application_id);
