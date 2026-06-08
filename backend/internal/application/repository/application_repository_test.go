package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/application/domain"
	"backend/internal/application/repository"
	"backend/internal/application/service"
	"backend/internal/testutil/dbtest"
)

// seedStudentAndJob creates a minimal student account, company account +
// profile, and an open job posting, returning (studentAccountID, jobID) so
// applications' foreign keys are satisfiable.
func seedStudentAndJob(ctx context.Context, pool *pgxpool.Pool, studentEmail, companyEmail string) (studentID, jobID string, err error) {
	if err = pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ('student', $1, 'hash') RETURNING id`,
		studentEmail,
	).Scan(&studentID); err != nil {
		return "", "", err
	}

	var companyAccountID string
	if err = pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ('company', $1, 'hash') RETURNING id`,
		companyEmail,
	).Scan(&companyAccountID); err != nil {
		return "", "", err
	}

	var companyID string
	if err = pool.QueryRow(ctx,
		`INSERT INTO company_profiles (account_id, company_name, business_description, culture, size)
			VALUES ($1, 'Sora Inc.', 'Software', 'Open', '50-100') RETURNING id`,
		companyAccountID,
	).Scan(&companyID); err != nil {
		return "", "", err
	}

	err = pool.QueryRow(ctx,
		`INSERT INTO job_postings (company_id, job_type, description, conditions, location, status)
			VALUES ($1, 'Engineer', 'An internship', '{}', 'Tokyo', 'open') RETURNING id`,
		companyID,
	).Scan(&jobID)
	return studentID, jobID, err
}

// --- Example-based integration tests (PBT-10) ---

func TestCreate_RoundTripsAndStartsWithEmptyHistory(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	studentID, jobID, err := seedStudentAndJob(ctx, pool, "student@example.com", "company@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, domain.Application{StudentID: studentID, JobID: jobID, Status: domain.StatusApplied})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	assert.Equal(t, domain.StatusApplied, created.Status)
	assert.Empty(t, created.StatusHistory)

	read, err := repo.FindByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, read.ID)
	assert.Equal(t, studentID, read.StudentID)
	assert.Equal(t, jobID, read.JobID)
	assert.Equal(t, domain.StatusApplied, read.Status)
	assert.Empty(t, read.StatusHistory)
}

func TestCreate_DuplicateApplicationViolatesUniqueConstraint(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	studentID, jobID, err := seedStudentAndJob(ctx, pool, "student@example.com", "company@example.com")
	require.NoError(t, err)

	_, err = repo.Create(ctx, domain.Application{StudentID: studentID, JobID: jobID, Status: domain.StatusApplied})
	require.NoError(t, err)

	// uq_applications_student_job — the database-level enforcement of the
	// duplicate-application invariant (PBT-03 ⑥), backstopping
	// ApplicationService.Submit's pre-check against races.
	_, err = repo.Create(ctx, domain.Application{StudentID: studentID, JobID: jobID, Status: domain.StatusApplied})
	assert.Error(t, err, "creating a second application for the same (student, job) pair must violate uq_applications_student_job")
}

func TestFindByStudentAndJob_NotFoundReturnsServiceSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	repo := repository.NewRepository(pool)

	_, err := repo.FindByStudentAndJob(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff", "ffffffff-ffff-ffff-ffff-fffffffffffe")

	require.ErrorIs(t, err, service.ErrNotFound)
}

// TestAppendStatusChange_UpdatesCurrentStatusAndAppendsHistoryAtomically
// exercises the transactional core of AppendStatusChange: the application's
// current status and its status_change_records history must change
// together, as a single atomic unit (the persistence half of the "status
// only moves along the documented lifecycle" invariant, PBT-03 ⑤).
func TestAppendStatusChange_UpdatesCurrentStatusAndAppendsHistoryAtomically(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	studentID, jobID, err := seedStudentAndJob(ctx, pool, "student@example.com", "company@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, domain.Application{StudentID: studentID, JobID: jobID, Status: domain.StatusApplied})
	require.NoError(t, err)

	now := time.Now().UTC()
	updated, err := repo.AppendStatusChange(ctx, created.ID, domain.StatusInReview, domain.StatusChangeRecord{
		FromStatus: domain.StatusApplied,
		ToStatus:   domain.StatusInReview,
		ChangedAt:  now,
		ChangedBy:  domain.ActorCompany,
	})
	require.NoError(t, err)

	assert.Equal(t, domain.StatusInReview, updated.Status)
	require.Len(t, updated.StatusHistory, 1)
	assert.Equal(t, domain.StatusApplied, updated.StatusHistory[0].FromStatus)
	assert.Equal(t, domain.StatusInReview, updated.StatusHistory[0].ToStatus)
	assert.Equal(t, domain.ActorCompany, updated.StatusHistory[0].ChangedBy)

	// Reload independently — both the status and the history entry must be
	// visible together (no half-applied state survives the transaction).
	reloaded, err := repo.FindByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusInReview, reloaded.Status)
	require.Len(t, reloaded.StatusHistory, 1)
}

func TestAppendStatusChange_UnknownApplicationReturnsServiceSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	repo := repository.NewRepository(pool)

	_, err := repo.AppendStatusChange(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff", domain.StatusInReview, domain.StatusChangeRecord{
		FromStatus: domain.StatusApplied,
		ToStatus:   domain.StatusInReview,
		ChangedAt:  time.Now().UTC(),
		ChangedBy:  domain.ActorCompany,
	})

	assert.ErrorIs(t, err, service.ErrNotFound)
}

func TestListByStudentID_ReturnsHistoryOrderedOldestFirst(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "status_change_records", "applications", "job_postings", "company_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	studentID, jobID, err := seedStudentAndJob(ctx, pool, "student@example.com", "company@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, domain.Application{StudentID: studentID, JobID: jobID, Status: domain.StatusApplied})
	require.NoError(t, err)

	t1 := time.Now().UTC()
	_, err = repo.AppendStatusChange(ctx, created.ID, domain.StatusInReview, domain.StatusChangeRecord{
		FromStatus: domain.StatusApplied, ToStatus: domain.StatusInReview, ChangedAt: t1, ChangedBy: domain.ActorCompany,
	})
	require.NoError(t, err)

	t2 := t1.Add(time.Hour)
	_, err = repo.AppendStatusChange(ctx, created.ID, domain.StatusOffered, domain.StatusChangeRecord{
		FromStatus: domain.StatusInReview, ToStatus: domain.StatusOffered, ChangedAt: t2, ChangedBy: domain.ActorCompany,
	})
	require.NoError(t, err)

	apps, err := repo.ListByStudentID(ctx, studentID)
	require.NoError(t, err)
	require.Len(t, apps, 1)
	require.Len(t, apps[0].StatusHistory, 2)
	assert.Equal(t, domain.StatusInReview, apps[0].StatusHistory[0].ToStatus, "history must be ordered oldest first")
	assert.Equal(t, domain.StatusOffered, apps[0].StatusHistory[1].ToStatus)
}
