// Package repository provides the pgx-backed implementations of CompanyJob's
// CompanyRepository and JobRepository (migrations 0003, 0004).
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/companyjob/domain"
	"backend/internal/companyjob/service"
)

// CompanyRepository persists CompanyProfile records in PostgreSQL via pgx.
//
// It satisfies companyjob/service.CompanyRepository (Upsert,
// FindByAccountID, FindByID), and that same shape — FindByAccountID +
// FindByID — is exactly what application/service.CompanyLookup requires,
// so this repository can be wired into both services directly.
type CompanyRepository struct {
	pool *pgxpool.Pool
}

// NewCompanyRepository builds a CompanyRepository backed by the given pool.
func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// Upsert creates the profile if none exists for the account, or updates it
// in place — mirroring the unique constraint on company_profiles.account_id
// (US-C2: "create or edit" is one operation).
func (r *CompanyRepository) Upsert(ctx context.Context, profile domain.CompanyProfile) (domain.CompanyProfile, error) {
	const query = `
		INSERT INTO company_profiles (account_id, company_name, business_description, culture, size)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (account_id) DO UPDATE SET
			company_name         = EXCLUDED.company_name,
			business_description = EXCLUDED.business_description,
			culture              = EXCLUDED.culture,
			size                 = EXCLUDED.size,
			updated_at           = now()
		RETURNING id, account_id, company_name, business_description, culture, size, updated_at`

	return r.scanOne(ctx, query,
		profile.AccountID, profile.CompanyName, profile.BusinessDescription, profile.Culture, profile.Size)
}

// FindByAccountID looks up the company profile owned by the given account.
func (r *CompanyRepository) FindByAccountID(ctx context.Context, accountID string) (domain.CompanyProfile, error) {
	const query = `
		SELECT id, account_id, company_name, business_description, culture, size, updated_at
		FROM company_profiles
		WHERE account_id = $1`

	return r.scanOne(ctx, query, accountID)
}

// FindByID looks up a company profile by its own ID — used both by
// JobService (resolving the owning company) and by Application's
// notification-recipient resolution (job.CompanyID -> account).
func (r *CompanyRepository) FindByID(ctx context.Context, id string) (domain.CompanyProfile, error) {
	const query = `
		SELECT id, account_id, company_name, business_description, culture, size, updated_at
		FROM company_profiles
		WHERE id = $1`

	return r.scanOne(ctx, query, id)
}

func (r *CompanyRepository) scanOne(ctx context.Context, query string, args ...any) (domain.CompanyProfile, error) {
	var profile domain.CompanyProfile
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&profile.ID, &profile.AccountID, &profile.CompanyName,
		&profile.BusinessDescription, &profile.Culture, &profile.Size, &profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CompanyProfile{}, service.ErrNotFound
		}
		return domain.CompanyProfile{}, err
	}
	return profile, nil
}
