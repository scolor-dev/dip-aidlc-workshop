// Package repository provides the pgx-backed implementation of
// Application's ApplicationRepository (migration
// 0005_create_applications.sql: applications + status_change_records).
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/application/domain"
	"backend/internal/application/service"
)

// Repository persists Application records and their status-change history
// in PostgreSQL via pgx, satisfying application/service.ApplicationRepository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository builds a Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Create inserts a new application (always starting "applied" — enforced
// by ApplicationService.Submit). The duplicate-application invariant is
// additionally enforced by the database via uq_applications_student_job;
// ApplicationService pre-checks via FindByStudentAndJob, so a constraint
// violation here indicates a race and is propagated as-is.
func (r *Repository) Create(ctx context.Context, app domain.Application) (domain.Application, error) {
	const query = `
		INSERT INTO applications (student_id, job_id, status)
		VALUES ($1, $2, $3)
		RETURNING id, student_id, job_id, status, applied_at`

	var created domain.Application
	var status string
	err := r.pool.QueryRow(ctx, query, app.StudentID, app.JobID, string(app.Status)).Scan(
		&created.ID, &created.StudentID, &created.JobID, &status, &created.AppliedAt,
	)
	if err != nil {
		return domain.Application{}, err
	}
	created.Status = domain.Status(status)
	created.StatusHistory = []domain.StatusChangeRecord{}
	return created, nil
}

// FindByID loads an application together with its full status-change history.
func (r *Repository) FindByID(ctx context.Context, id string) (domain.Application, error) {
	const query = `
		SELECT id, student_id, job_id, status, applied_at
		FROM applications
		WHERE id = $1`

	return r.loadOne(ctx, query, id)
}

// FindByStudentAndJob looks up the (at most one) application for a given
// (student, job) pair — the lookup ApplicationService.Submit uses to
// enforce the duplicate-application invariant (uq_applications_student_job).
func (r *Repository) FindByStudentAndJob(ctx context.Context, studentID, jobID string) (domain.Application, error) {
	const query = `
		SELECT id, student_id, job_id, status, applied_at
		FROM applications
		WHERE student_id = $1 AND job_id = $2`

	return r.loadOne(ctx, query, studentID, jobID)
}

// ListByStudentID returns every application a student has submitted (US-S7),
// each with its full status-change history.
func (r *Repository) ListByStudentID(ctx context.Context, studentID string) ([]domain.Application, error) {
	const query = `
		SELECT id, student_id, job_id, status, applied_at
		FROM applications
		WHERE student_id = $1
		ORDER BY applied_at DESC`

	return r.loadMany(ctx, query, studentID)
}

// ListByJobID returns every application received for a job posting (US-C5),
// each with its full status-change history.
func (r *Repository) ListByJobID(ctx context.Context, jobID string) ([]domain.Application, error) {
	const query = `
		SELECT id, student_id, job_id, status, applied_at
		FROM applications
		WHERE job_id = $1
		ORDER BY applied_at DESC`

	return r.loadMany(ctx, query, jobID)
}

// AppendStatusChange atomically updates the application's current status
// and appends a record to its history — within a single transaction, so
// the two writes that represent one logical transition (current state +
// history entry) are never observed half-applied. This is the persistence
// half of the "status only moves along the documented lifecycle" invariant
// whose validation lives in ApplicationService.transition / domain.CanTransition.
func (r *Repository) AppendStatusChange(ctx context.Context, applicationID string, newStatus domain.Status, record domain.StatusChangeRecord) (domain.Application, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Application{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const updateQuery = `
		UPDATE applications SET status = $2
		WHERE id = $1
		RETURNING id, student_id, job_id, status, applied_at`

	var app domain.Application
	var status string
	err = tx.QueryRow(ctx, updateQuery, applicationID, string(newStatus)).Scan(
		&app.ID, &app.StudentID, &app.JobID, &status, &app.AppliedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Application{}, service.ErrNotFound
		}
		return domain.Application{}, err
	}
	app.Status = domain.Status(status)

	const insertQuery = `
		INSERT INTO status_change_records (application_id, from_status, to_status, changed_at, changed_by)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := tx.Exec(ctx, insertQuery,
		applicationID, string(record.FromStatus), string(record.ToStatus), record.ChangedAt, string(record.ChangedBy),
	); err != nil {
		return domain.Application{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Application{}, err
	}

	history, err := r.loadHistory(ctx, applicationID)
	if err != nil {
		return domain.Application{}, err
	}
	app.StatusHistory = history
	return app, nil
}

func (r *Repository) loadOne(ctx context.Context, query string, args ...any) (domain.Application, error) {
	var app domain.Application
	var status string
	err := r.pool.QueryRow(ctx, query, args...).Scan(&app.ID, &app.StudentID, &app.JobID, &status, &app.AppliedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Application{}, service.ErrNotFound
		}
		return domain.Application{}, err
	}
	app.Status = domain.Status(status)

	history, err := r.loadHistory(ctx, app.ID)
	if err != nil {
		return domain.Application{}, err
	}
	app.StatusHistory = history
	return app, nil
}

func (r *Repository) loadMany(ctx context.Context, query string, args ...any) ([]domain.Application, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	apps := make([]domain.Application, 0)
	for rows.Next() {
		var app domain.Application
		var status string
		if err := rows.Scan(&app.ID, &app.StudentID, &app.JobID, &status, &app.AppliedAt); err != nil {
			return nil, err
		}
		app.Status = domain.Status(status)
		apps = append(apps, app)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load each application's history separately (no caching layer —
	// nfr-design-patterns.md §3 — direct, straightforward queries).
	for i := range apps {
		history, err := r.loadHistory(ctx, apps[i].ID)
		if err != nil {
			return nil, err
		}
		apps[i].StatusHistory = history
	}
	return apps, nil
}

func (r *Repository) loadHistory(ctx context.Context, applicationID string) ([]domain.StatusChangeRecord, error) {
	const query = `
		SELECT from_status, to_status, changed_at, changed_by
		FROM status_change_records
		WHERE application_id = $1
		ORDER BY changed_at ASC`

	rows, err := r.pool.Query(ctx, query, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	history := make([]domain.StatusChangeRecord, 0)
	for rows.Next() {
		var record domain.StatusChangeRecord
		var from, to, changedBy string
		if err := rows.Scan(&from, &to, &record.ChangedAt, &changedBy); err != nil {
			return nil, err
		}
		record.FromStatus = domain.Status(from)
		record.ToStatus = domain.Status(to)
		record.ChangedBy = domain.Actor(changedBy)
		history = append(history, record)
	}
	return history, rows.Err()
}
