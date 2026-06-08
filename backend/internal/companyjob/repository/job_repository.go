package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/companyjob/domain"
	"backend/internal/companyjob/service"
	searchservice "backend/internal/search/service"
)

// JobRepository persists JobPosting records in PostgreSQL via pgx.
//
// Beyond companyjob/service.JobRepository (Create, Update, FindByID,
// ListByCompanyID), it also implements:
//   - search/service.JobSearchRepository (Search, FindOpenByID)
//   - recommendation/service.JobRepository (ListOpen)
//
// All three read paths share the same idx_job_postings_status-backed
// "WHERE status = 'open'" filter at the query level — the first line of
// defense for the "search/recommendation results are open postings only"
// invariant (re-asserted in application code per nfr-design-patterns.md §3
// and search_service.go's documentation). Consolidating these query
// methods on one struct avoids duplicating that SQL across modules while
// keeping each consumer's interface narrow (Go structural typing).
type JobRepository struct {
	pool *pgxpool.Pool
}

// NewJobRepository builds a JobRepository backed by the given pool.
func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{pool: pool}
}

// Create inserts a new job posting (always starting "open" — enforced by
// JobService.Create) and returns it with its generated ID and timestamps.
func (r *JobRepository) Create(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	conditions, err := json.Marshal(posting.Conditions)
	if err != nil {
		return domain.JobPosting{}, err
	}

	const query = `
		INSERT INTO job_postings (company_id, job_type, description, conditions, location, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, company_id, job_type, description, conditions, location, status, created_at, updated_at`

	return r.scanOne(ctx, query,
		posting.CompanyID, posting.JobType, posting.Description, conditions, posting.Location, string(posting.Status))
}

// Update overwrites the editable fields (and status) of an existing
// posting — used by JobService.Update (US-C4) and JobService.Close
// (publication-state changes).
func (r *JobRepository) Update(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	conditions, err := json.Marshal(posting.Conditions)
	if err != nil {
		return domain.JobPosting{}, err
	}

	const query = `
		UPDATE job_postings SET
			job_type    = $2,
			description = $3,
			conditions  = $4,
			location    = $5,
			status      = $6,
			updated_at  = now()
		WHERE id = $1
		RETURNING id, company_id, job_type, description, conditions, location, status, created_at, updated_at`

	return r.scanOne(ctx, query,
		posting.ID, posting.JobType, posting.Description, conditions, posting.Location, string(posting.Status))
}

// FindByID looks up a posting by its primary key, regardless of status —
// used for ownership checks and detail lookups that must see closed
// postings too (e.g. Application referencing a since-closed job).
func (r *JobRepository) FindByID(ctx context.Context, id string) (domain.JobPosting, error) {
	const query = `
		SELECT id, company_id, job_type, description, conditions, location, status, created_at, updated_at
		FROM job_postings
		WHERE id = $1`

	return r.scanOne(ctx, query, id)
}

// ListByCompanyID returns every posting owned by a company, regardless of
// status — used for the company's own posting-management views.
func (r *JobRepository) ListByCompanyID(ctx context.Context, companyID string) ([]domain.JobPosting, error) {
	const query = `
		SELECT id, company_id, job_type, description, conditions, location, status, created_at, updated_at
		FROM job_postings
		WHERE company_id = $1
		ORDER BY created_at DESC`

	return r.scanMany(ctx, query, companyID)
}

// Search returns open postings matching the given filters (US-S3).
// "status = 'open'" is applied at the query level (idx_job_postings_status)
// — the first enforcement point of the "results are open postings only"
// invariant; SearchService re-asserts it in application code.
func (r *JobRepository) Search(ctx context.Context, criteria searchservice.Criteria) ([]domain.JobPosting, error) {
	const query = `
		SELECT id, company_id, job_type, description, conditions, location, status, created_at, updated_at
		FROM job_postings
		WHERE status = 'open'
			AND ($1 = '' OR job_type = $1)
			AND ($2 = '' OR location = $2)
			AND ($3 = '' OR description ILIKE '%' || $3 || '%' OR job_type ILIKE '%' || $3 || '%')
		ORDER BY created_at DESC`

	return r.scanMany(ctx, query, criteria.JobType, criteria.Location, criteria.Keyword)
}

// FindOpenByID looks up a single open posting by ID (US-S5). Closed
// postings are intentionally invisible through this path — the
// query-level half of "closed postings aren't viewable via discovery".
func (r *JobRepository) FindOpenByID(ctx context.Context, id string) (domain.JobPosting, error) {
	const query = `
		SELECT id, company_id, job_type, description, conditions, location, status, created_at, updated_at
		FROM job_postings
		WHERE id = $1 AND status = 'open'`

	return r.scanOne(ctx, query, id)
}

// ListOpen returns every open posting — the candidate pool Recommendation
// scores against (US-S4).
func (r *JobRepository) ListOpen(ctx context.Context) ([]domain.JobPosting, error) {
	const query = `
		SELECT id, company_id, job_type, description, conditions, location, status, created_at, updated_at
		FROM job_postings
		WHERE status = 'open'
		ORDER BY created_at DESC`

	return r.scanMany(ctx, query)
}

func (r *JobRepository) scanOne(ctx context.Context, query string, args ...any) (domain.JobPosting, error) {
	row := r.pool.QueryRow(ctx, query, args...)
	posting, err := scanJobPosting(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.JobPosting{}, service.ErrNotFound
		}
		return domain.JobPosting{}, err
	}
	return posting, nil
}

func (r *JobRepository) scanMany(ctx context.Context, query string, args ...any) ([]domain.JobPosting, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	postings := make([]domain.JobPosting, 0)
	for rows.Next() {
		posting, err := scanJobPosting(rows)
		if err != nil {
			return nil, err
		}
		postings = append(postings, posting)
	}
	return postings, rows.Err()
}

// rowScanner abstracts over pgx.Row and pgx.Rows so a single scan routine
// serves both single-row and multi-row queries.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanJobPosting(row rowScanner) (domain.JobPosting, error) {
	var (
		posting    domain.JobPosting
		status     string
		conditions []byte
	)

	if err := row.Scan(
		&posting.ID, &posting.CompanyID, &posting.JobType, &posting.Description,
		&conditions, &posting.Location, &status, &posting.CreatedAt, &posting.UpdatedAt,
	); err != nil {
		return domain.JobPosting{}, err
	}

	posting.Status = domain.JobStatus(status)
	if err := json.Unmarshal(conditions, &posting.Conditions); err != nil {
		return domain.JobPosting{}, err
	}
	return posting, nil
}
