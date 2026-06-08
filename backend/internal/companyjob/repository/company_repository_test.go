package repository_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/companyjob/domain"
	"backend/internal/companyjob/repository"
	"backend/internal/companyjob/service"
	"backend/internal/testutil/dbtest"
)

// seedCompanyAccount inserts a minimal account row so company_profiles'
// foreign key (account_id -> accounts.id) is satisfiable, and returns its
// ID. Takes only a context and pool (no *testing.T) so it is reusable from
// inside rapid.Check, which supplies a *rapid.T instead.
func seedCompanyAccount(ctx context.Context, pool *pgxpool.Pool, email string) (string, error) {
	var id string
	err := pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ('company', $1, 'hash') RETURNING id`,
		email,
	).Scan(&id)
	return id, err
}

// --- Example-based integration tests (PBT-10) ---

func TestCompanyUpsert_CreatesThenUpdatesInPlace(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewCompanyRepository(pool)

	accountID, err := seedCompanyAccount(ctx, pool, "company@example.com")
	require.NoError(t, err)

	created, err := repo.Upsert(ctx, domain.CompanyProfile{
		AccountID: accountID, CompanyName: "Sora Inc.", BusinessDescription: "Software", Culture: "Open", Size: "50-100",
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)

	updated, err := repo.Upsert(ctx, domain.CompanyProfile{
		AccountID: accountID, CompanyName: "Sora Incorporated", BusinessDescription: "Software & Hardware", Culture: "Flat", Size: "100-500",
	})
	require.NoError(t, err)

	assert.Equal(t, created.ID, updated.ID, "upserting again for the same account must edit in place")
	assert.Equal(t, "Sora Incorporated", updated.CompanyName)
	assert.Equal(t, "100-500", updated.Size)
}

func TestCompanyFindByID_NotFoundReturnsServiceSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "company_profiles", "accounts")
	repo := repository.NewCompanyRepository(pool)

	_, err := repo.FindByID(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff")

	require.ErrorIs(t, err, service.ErrNotFound)
}

// --- Property-based test (PBT-02: round-trip) ---

// TestProperty_CompanyUpsertThenFindRoundTrips covers the "DB write/read
// round-trip" property (code generation plan §2) for company profiles:
// Upsert followed by FindByAccountID/FindByID must return values
// observationally equal to what was written.
func TestProperty_CompanyUpsertThenFindRoundTrips(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()
	repo := repository.NewCompanyRepository(pool)

	rapid.Check(t, func(rt *rapid.T) {
		dbtest.Reset(t, pool, "company_profiles", "accounts")

		accountID, err := seedCompanyAccount(ctx, pool, "company@example.com")
		if err != nil {
			rt.Fatalf("failed to seed account: %v", err)
		}

		profile := domain.CompanyProfile{
			AccountID:           accountID,
			CompanyName:         rapid.StringN(1, 60, -1).Draw(rt, "company_name"),
			BusinessDescription: rapid.StringN(0, 200, -1).Draw(rt, "business_description"),
			Culture:             rapid.StringN(0, 100, -1).Draw(rt, "culture"),
			Size:                rapid.SampledFrom([]string{"1-10", "10-50", "50-100", "100-500", "500+"}).Draw(rt, "size"),
		}

		written, err := repo.Upsert(ctx, profile)
		if err != nil {
			rt.Fatalf("Upsert must succeed for a structurally valid profile: %v", err)
		}

		read, err := repo.FindByAccountID(ctx, accountID)
		if err != nil {
			rt.Fatalf("FindByAccountID must find the just-written profile: %v", err)
		}
		if read.ID != written.ID {
			rt.Fatalf("round-trip ID mismatch: wrote %q, read %q", written.ID, read.ID)
		}
		if read.CompanyName != profile.CompanyName {
			rt.Fatalf("round-trip CompanyName mismatch: wrote %q, read %q", profile.CompanyName, read.CompanyName)
		}
		if read.BusinessDescription != profile.BusinessDescription {
			rt.Fatalf("round-trip BusinessDescription mismatch: wrote %q, read %q", profile.BusinessDescription, read.BusinessDescription)
		}
		if read.Culture != profile.Culture {
			rt.Fatalf("round-trip Culture mismatch: wrote %q, read %q", profile.Culture, read.Culture)
		}
		if read.Size != profile.Size {
			rt.Fatalf("round-trip Size mismatch: wrote %q, read %q", profile.Size, read.Size)
		}
	})
}
