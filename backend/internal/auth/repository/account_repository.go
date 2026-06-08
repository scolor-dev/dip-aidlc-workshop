// Package repository provides the pgx-backed implementation of Auth's
// AccountRepository (migration 0001_create_accounts.sql).
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/auth/domain"
)

// AccountRepository persists Account records in PostgreSQL via pgx,
// satisfying auth/service.AccountRepository.
type AccountRepository struct {
	pool *pgxpool.Pool
}

// NewAccountRepository builds an AccountRepository backed by the given pool.
func NewAccountRepository(pool *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{pool: pool}
}

// Create inserts a new account and returns it with its generated ID and
// timestamp. The email-uniqueness invariant is enforced by the database via
// idx_accounts_email (unique index on lower(email)); AuthService.Register
// also pre-checks for an existing account, so a constraint violation here
// indicates a race and is propagated as-is for fail-fast handling upstream.
func (r *AccountRepository) Create(ctx context.Context, account domain.Account) (domain.Account, error) {
	const query = `
		INSERT INTO accounts (account_type, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, account_type, email, password_hash, created_at`

	var created domain.Account
	err := r.pool.QueryRow(ctx, query, string(account.AccountType), account.Email, account.PasswordHash).Scan(
		&created.ID, &created.AccountType, &created.Email, &created.PasswordHash, &created.CreatedAt,
	)
	if err != nil {
		return domain.Account{}, err
	}
	return created, nil
}

// FindByEmail looks up an account by its normalized email, matching the
// case-insensitive unique index (lower(email)).
func (r *AccountRepository) FindByEmail(ctx context.Context, email string) (domain.Account, error) {
	const query = `
		SELECT id, account_type, email, password_hash, created_at
		FROM accounts
		WHERE lower(email) = lower($1)`

	return r.scanOne(ctx, query, email)
}

// FindByID looks up an account by its primary key.
func (r *AccountRepository) FindByID(ctx context.Context, id string) (domain.Account, error) {
	const query = `
		SELECT id, account_type, email, password_hash, created_at
		FROM accounts
		WHERE id = $1`

	return r.scanOne(ctx, query, id)
}

func (r *AccountRepository) scanOne(ctx context.Context, query string, arg any) (domain.Account, error) {
	var account domain.Account
	err := r.pool.QueryRow(ctx, query, arg).Scan(
		&account.ID, &account.AccountType, &account.Email, &account.PasswordHash, &account.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Account{}, ErrNotFound
		}
		return domain.Account{}, err
	}
	return account, nil
}

// ErrNotFound is returned when no account matches the lookup criteria.
// AuthService treats any FindBy* error as "not found" / "invalid
// credentials", so this is primarily useful for logging and tests.
var ErrNotFound = errors.New("account not found")
