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
	searchservice "backend/internal/search/service"
	"backend/internal/testutil/dbtest"
	"backend/internal/testutil/generators"
)

// seedCompany inserts an account + company profile so job_postings'
// foreign key (company_id -> company_profiles.id) is satisfiable, and
// returns the company profile ID. No *testing.T, so it is reusable from
// inside rapid.Check.
func seedCompany(ctx context.Context, pool *pgxpool.Pool, email string) (string, error) {
	var accountID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ('company', $1, 'hash') RETURNING id`,
		email,
	).Scan(&accountID); err != nil {
		return "", err
	}

	var companyID string
	err := pool.QueryRow(ctx,
		`INSERT INTO company_profiles (account_id, company_name, business_description, culture, size)
			VALUES ($1, 'Sora Inc.', 'Software', 'Open', '50-100') RETURNING id`,
		accountID,
	).Scan(&companyID)
	return companyID, err
}

func newPosting(companyID string, jobType, location string, status domain.JobStatus) domain.JobPosting {
	return domain.JobPosting{
		CompanyID:   companyID,
		JobType:     jobType,
		Description: "An internship for " + jobType,
		Conditions: domain.JobConditions{
			Salary:         "200,000 - 300,000 JPY/month",
			WorkingHours:   "9:00-18:00",
			RequiredSkills: []string{"Go", "SQL"},
		},
		Location: location,
		Status:   status,
	}
}

// --- Example-based integration tests (PBT-10) ---

func TestJobCreate_DefaultsAndUpdate(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewJobRepository(pool)

	companyID, err := seedCompany(ctx, pool, "company@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, newPosting(companyID, "Engineer", "Tokyo", domain.JobStatusOpen))
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	assert.Equal(t, domain.JobStatusOpen, created.Status)
	assert.Equal(t, []string{"Go", "SQL"}, created.Conditions.RequiredSkills)

	created.Description = "Updated description"
	created.Status = domain.JobStatusClosed
	updated, err := repo.Update(ctx, created)
	require.NoError(t, err)

	assert.Equal(t, created.ID, updated.ID)
	assert.Equal(t, "Updated description", updated.Description)
	assert.Equal(t, domain.JobStatusClosed, updated.Status)
}

func TestJobFindByID_NotFoundReturnsServiceSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "job_postings", "company_profiles", "accounts")
	repo := repository.NewJobRepository(pool)

	_, err := repo.FindByID(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff")

	require.ErrorIs(t, err, service.ErrNotFound)
}

func TestListByCompanyID_ReturnsOnlyThatCompanysPostingsRegardlessOfStatus(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewJobRepository(pool)

	companyA, err := seedCompany(ctx, pool, "company-a@example.com")
	require.NoError(t, err)
	companyB, err := seedCompany(ctx, pool, "company-b@example.com")
	require.NoError(t, err)

	openA, err := repo.Create(ctx, newPosting(companyA, "Engineer", "Tokyo", domain.JobStatusOpen))
	require.NoError(t, err)
	closedA, err := repo.Create(ctx, newPosting(companyA, "Designer", "Osaka", domain.JobStatusClosed))
	require.NoError(t, err)
	_, err = repo.Create(ctx, newPosting(companyB, "Engineer", "Tokyo", domain.JobStatusOpen))
	require.NoError(t, err)

	postings, err := repo.ListByCompanyID(ctx, companyA)
	require.NoError(t, err)

	ids := make([]string, len(postings))
	for i, p := range postings {
		ids[i] = p.ID
	}
	assert.ElementsMatch(t, []string{openA.ID, closedA.ID}, ids,
		"ListByCompanyID must return the company's own postings regardless of status, and no one else's")
}

// TestQueryLevelOpenFilter_Search_FindOpenByID_ListOpen pins down the
// "WHERE status = 'open'" filter shared by Search, FindOpenByID and
// ListOpen — the query-level half of the "search/recommendation results
// are open postings only" invariant (the other half is re-asserted in
// SearchService/RecommendationService application code).
func TestQueryLevelOpenFilter_Search_FindOpenByID_ListOpen(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewJobRepository(pool)

	companyID, err := seedCompany(ctx, pool, "company@example.com")
	require.NoError(t, err)

	open, err := repo.Create(ctx, newPosting(companyID, "Engineer", "Tokyo", domain.JobStatusOpen))
	require.NoError(t, err)
	closed, err := repo.Create(ctx, newPosting(companyID, "Engineer", "Tokyo", domain.JobStatusClosed))
	require.NoError(t, err)

	t.Run("Search excludes closed postings", func(t *testing.T) {
		results, err := repo.Search(ctx, searchservice.Criteria{JobType: "Engineer"})
		require.NoError(t, err)

		ids := make([]string, len(results))
		for i, p := range results {
			ids[i] = p.ID
		}
		assert.Contains(t, ids, open.ID)
		assert.NotContains(t, ids, closed.ID)
	})

	t.Run("FindOpenByID hides closed postings", func(t *testing.T) {
		_, err := repo.FindOpenByID(ctx, open.ID)
		assert.NoError(t, err)

		_, err = repo.FindOpenByID(ctx, closed.ID)
		assert.ErrorIs(t, err, service.ErrNotFound, "a closed posting must be invisible through the open-only lookup")
	})

	t.Run("ListOpen excludes closed postings", func(t *testing.T) {
		results, err := repo.ListOpen(ctx)
		require.NoError(t, err)

		ids := make([]string, len(results))
		for i, p := range results {
			ids[i] = p.ID
		}
		assert.Contains(t, ids, open.ID)
		assert.NotContains(t, ids, closed.ID)
	})
}

// --- Property-based test (PBT-02: round-trip) ---

// TestProperty_JobCreateThenFindRoundTrips covers the "DB write/read
// round-trip" property (code generation plan §2) for job postings: the
// JSONB Conditions and its nested RequiredSkills slice must survive a
// write/read cycle losslessly, including edge cases like empty slices,
// long descriptions and unicode text generated by generators.JobPosting.
func TestProperty_JobCreateThenFindRoundTrips(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()
	repo := repository.NewJobRepository(pool)

	rapid.Check(t, func(rt *rapid.T) {
		dbtest.Reset(t, pool, "job_postings", "company_profiles", "accounts")

		companyID, err := seedCompany(ctx, pool, "company@example.com")
		if err != nil {
			rt.Fatalf("failed to seed company: %v", err)
		}

		posting := generators.JobPosting(rt)
		posting.CompanyID = companyID

		written, err := repo.Create(ctx, posting)
		if err != nil {
			rt.Fatalf("Create must succeed for a structurally valid posting: %v", err)
		}

		read, err := repo.FindByID(ctx, written.ID)
		if err != nil {
			rt.Fatalf("FindByID must find the just-written posting: %v", err)
		}

		if read.JobType != posting.JobType {
			rt.Fatalf("round-trip JobType mismatch: wrote %q, read %q", posting.JobType, read.JobType)
		}
		if read.Description != posting.Description {
			rt.Fatalf("round-trip Description mismatch: wrote %q, read %q", posting.Description, read.Description)
		}
		if read.Location != posting.Location {
			rt.Fatalf("round-trip Location mismatch: wrote %q, read %q", posting.Location, read.Location)
		}
		if read.Status != posting.Status {
			rt.Fatalf("round-trip Status mismatch: wrote %q, read %q", posting.Status, read.Status)
		}
		if read.Conditions.Salary != posting.Conditions.Salary || read.Conditions.WorkingHours != posting.Conditions.WorkingHours {
			rt.Fatalf("round-trip Conditions mismatch: wrote %+v, read %+v", posting.Conditions, read.Conditions)
		}
		if !equalStringSlices(read.Conditions.RequiredSkills, posting.Conditions.RequiredSkills) {
			rt.Fatalf("round-trip RequiredSkills mismatch: wrote %v, read %v", posting.Conditions.RequiredSkills, read.Conditions.RequiredSkills)
		}
	})
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
