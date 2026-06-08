// Package repository provides the pgx-backed implementation of
// StudentProfile's ProfileRepository (migration 0002_create_student_profiles.sql).
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/studentprofile/domain"
	"backend/internal/studentprofile/service"
)

// Repository persists StudentProfile records in PostgreSQL via pgx.
//
// It satisfies studentprofile/service.ProfileRepository (Upsert,
// FindByAccountID), and additionally provides FindByID — required by
// application/service.StudentProfileLookup (US-C6 "applicant profile
// viewing") — so the same repository instance can be wired into both
// services (Go's structural typing: a concrete type may satisfy several
// narrow, consumer-defined interfaces).
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository builds a Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// Upsert creates the profile if none exists for the account, or updates it
// in place otherwise — mirroring the unique constraint on
// student_profiles.account_id (US-S2: "create or edit" is one operation).
func (r *Repository) Upsert(ctx context.Context, profile domain.StudentProfile) (domain.StudentProfile, error) {
	basicInfo, err := json.Marshal(profile.BasicInfo)
	if err != nil {
		return domain.StudentProfile{}, err
	}
	desiredConditions, err := json.Marshal(profile.DesiredConditions)
	if err != nil {
		return domain.StudentProfile{}, err
	}

	const query = `
		INSERT INTO student_profiles (account_id, basic_info, self_introduction, skills, desired_conditions)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (account_id) DO UPDATE SET
			basic_info         = EXCLUDED.basic_info,
			self_introduction  = EXCLUDED.self_introduction,
			skills             = EXCLUDED.skills,
			desired_conditions = EXCLUDED.desired_conditions,
			updated_at         = now()
		RETURNING id, account_id, basic_info, self_introduction, skills, desired_conditions, updated_at`

	return r.scanOne(ctx, query, profile.AccountID, basicInfo, profile.SelfIntroduction, profile.Skills, desiredConditions)
}

// FindByAccountID looks up the profile owned by the given account.
// Returns service.ErrNotFound when none exists — the sentinel
// ProfileService.Get/IsComplete check via errors.Is.
func (r *Repository) FindByAccountID(ctx context.Context, accountID string) (domain.StudentProfile, error) {
	const query = `
		SELECT id, account_id, basic_info, self_introduction, skills, desired_conditions, updated_at
		FROM student_profiles
		WHERE account_id = $1`

	return r.scanOne(ctx, query, accountID)
}

// FindByID looks up a profile by its own ID (used by Application's
// GetApplicantProfile — US-C6).
func (r *Repository) FindByID(ctx context.Context, id string) (domain.StudentProfile, error) {
	const query = `
		SELECT id, account_id, basic_info, self_introduction, skills, desired_conditions, updated_at
		FROM student_profiles
		WHERE id = $1`

	return r.scanOne(ctx, query, id)
}

func (r *Repository) scanOne(ctx context.Context, query string, args ...any) (domain.StudentProfile, error) {
	var (
		profile           domain.StudentProfile
		basicInfo         []byte
		desiredConditions []byte
	)

	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&profile.ID, &profile.AccountID, &basicInfo, &profile.SelfIntroduction,
		&profile.Skills, &desiredConditions, &profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.StudentProfile{}, service.ErrNotFound
		}
		return domain.StudentProfile{}, err
	}

	if err := json.Unmarshal(basicInfo, &profile.BasicInfo); err != nil {
		return domain.StudentProfile{}, err
	}
	if err := json.Unmarshal(desiredConditions, &profile.DesiredConditions); err != nil {
		return domain.StudentProfile{}, err
	}
	return profile, nil
}
