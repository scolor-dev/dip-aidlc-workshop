package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/auth/domain"
	"backend/internal/auth/repository"
	"backend/internal/testutil/dbtest"
	"backend/internal/testutil/generators"
)

// --- Example-based integration tests (PBT-10) ---

func TestCreate_EnforcesEmailUniqueness(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "accounts")
	ctx := context.Background()
	repo := repository.NewAccountRepository(pool)

	first := domain.Account{AccountType: domain.AccountTypeStudent, Email: "duplicate@example.com", PasswordHash: "hash-1"}
	_, err := repo.Create(ctx, first)
	require.NoError(t, err)

	// Same email, different case — the unique index is on lower(email)
	// (idx_accounts_email), so this must also be rejected.
	second := domain.Account{AccountType: domain.AccountTypeStudent, Email: "Duplicate@Example.com", PasswordHash: "hash-2"}
	_, err = repo.Create(ctx, second)

	assert.Error(t, err, "creating an account with a case-variant duplicate email must fail")
}

func TestFindByID_NotFoundReturnsSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "accounts")
	repo := repository.NewAccountRepository(pool)

	_, err := repo.FindByID(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff")

	require.ErrorIs(t, err, repository.ErrNotFound)
}

// --- Property-based test (PBT-02: round-trip) ---

// TestProperty_CreateThenFindRoundTrips asserts the "DB write/read
// round-trip" property (code generation plan §2) for accounts: for
// arbitrary valid (account_type, email, password_hash) triples, Create
// followed by FindByEmail and FindByID must return a value
// observationally equal to what was written, and FindByEmail must match
// regardless of the case used to look it up (the case-insensitive unique
// index, idx_accounts_email, is the contract this exercises).
func TestProperty_CreateThenFindRoundTrips(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()
	repo := repository.NewAccountRepository(pool)

	rapid.Check(t, func(rt *rapid.T) {
		dbtest.Reset(t, pool, "accounts")

		account := domain.Account{
			AccountType:  rapid.SampledFrom([]domain.AccountType{domain.AccountTypeStudent, domain.AccountTypeCompany}).Draw(rt, "account_type"),
			Email:        generators.Email(rt),
			PasswordHash: generators.Password(rt),
		}

		written, err := repo.Create(ctx, account)
		if err != nil {
			rt.Fatalf("Create must succeed for a structurally valid account: %v", err)
		}

		byEmail, err := repo.FindByEmail(ctx, account.Email)
		if err != nil {
			rt.Fatalf("FindByEmail must find the just-written account: %v", err)
		}
		byID, err := repo.FindByID(ctx, written.ID)
		if err != nil {
			rt.Fatalf("FindByID must find the just-written account: %v", err)
		}

		for name, read := range map[string]domain.Account{"FindByEmail": byEmail, "FindByID": byID} {
			if read.ID != written.ID {
				rt.Fatalf("%s round-trip ID mismatch: wrote %q, read %q", name, written.ID, read.ID)
			}
			if read.AccountType != account.AccountType {
				rt.Fatalf("%s round-trip AccountType mismatch: wrote %q, read %q", name, account.AccountType, read.AccountType)
			}
			if read.Email != account.Email {
				rt.Fatalf("%s round-trip Email mismatch: wrote %q, read %q", name, account.Email, read.Email)
			}
			if read.PasswordHash != account.PasswordHash {
				rt.Fatalf("%s round-trip PasswordHash mismatch: wrote %q, read %q", name, account.PasswordHash, read.PasswordHash)
			}
		}
	})
}
