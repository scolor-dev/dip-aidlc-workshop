package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/companyjob/domain"
	"backend/internal/companyjob/service"
	"backend/internal/platform/apperror"
)

// fakeCompanyRepository is an in-memory stand-in for the pgx-backed
// CompanyRepository, keyed by account ID (one profile per account) and ID.
type fakeCompanyRepository struct {
	mu        sync.Mutex
	byAccount map[string]domain.CompanyProfile
	byID      map[string]domain.CompanyProfile
	nextID    int
}

func newFakeCompanyRepository() *fakeCompanyRepository {
	return &fakeCompanyRepository{byAccount: map[string]domain.CompanyProfile{}, byID: map[string]domain.CompanyProfile{}}
}

func (f *fakeCompanyRepository) Upsert(_ context.Context, profile domain.CompanyProfile) (domain.CompanyProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	existing, ok := f.byAccount[profile.AccountID]
	if ok {
		profile.ID = existing.ID
	} else {
		f.nextID++
		profile.ID = "company-" + itoa(f.nextID)
	}
	f.byAccount[profile.AccountID] = profile
	f.byID[profile.ID] = profile
	return profile, nil
}

func (f *fakeCompanyRepository) FindByAccountID(_ context.Context, accountID string) (domain.CompanyProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	profile, ok := f.byAccount[accountID]
	if !ok {
		return domain.CompanyProfile{}, service.ErrNotFound
	}
	return profile, nil
}

func (f *fakeCompanyRepository) FindByID(_ context.Context, id string) (domain.CompanyProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	profile, ok := f.byID[id]
	if !ok {
		return domain.CompanyProfile{}, service.ErrNotFound
	}
	return profile, nil
}

// fakeJobRepository is an in-memory stand-in for the pgx-backed JobRepository.
type fakeJobRepository struct {
	mu     sync.Mutex
	byID   map[string]domain.JobPosting
	nextID int
}

func newFakeJobRepository() *fakeJobRepository {
	return &fakeJobRepository{byID: map[string]domain.JobPosting{}}
}

func (f *fakeJobRepository) Create(_ context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	posting.ID = "job-" + itoa(f.nextID)
	f.byID[posting.ID] = posting
	return posting, nil
}

func (f *fakeJobRepository) Update(_ context.Context, posting domain.JobPosting) (domain.JobPosting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.byID[posting.ID]; !ok {
		return domain.JobPosting{}, service.ErrNotFound
	}
	f.byID[posting.ID] = posting
	return posting, nil
}

func (f *fakeJobRepository) FindByID(_ context.Context, id string) (domain.JobPosting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	posting, ok := f.byID[id]
	if !ok {
		return domain.JobPosting{}, service.ErrNotFound
	}
	return posting, nil
}

func (f *fakeJobRepository) ListByCompanyID(_ context.Context, companyID string) ([]domain.JobPosting, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result []domain.JobPosting
	for _, p := range f.byID {
		if p.CompanyID == companyID {
			result = append(result, p)
		}
	}
	return result, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func appErrCode(t *testing.T, err error) apperror.Code {
	t.Helper()
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr), "expected an *apperror.AppError, got %T: %v", err, err)
	return appErr.Code
}

// --- Example-based tests for CompanyService (PBT-10) ---

func TestSaveCompanyProfile_CreatesThenUpdatesInPlace(t *testing.T) {
	repo := newFakeCompanyRepository()
	svc := service.NewCompanyService(repo)
	ctx := context.Background()

	created, err := svc.SaveProfile(ctx, service.SaveCompanyInput{AccountID: "account-1", CompanyName: "Acme"})
	require.NoError(t, err)

	updated, err := svc.SaveProfile(ctx, service.SaveCompanyInput{AccountID: "account-1", CompanyName: "Acme Inc.", Size: "50-100"})
	require.NoError(t, err)

	assert.Equal(t, created.ID, updated.ID)
	assert.Equal(t, "Acme Inc.", updated.CompanyName)
}

func TestSaveCompanyProfile_RequiresCompanyName(t *testing.T) {
	svc := service.NewCompanyService(newFakeCompanyRepository())

	_, err := svc.SaveProfile(context.Background(), service.SaveCompanyInput{AccountID: "account-1"})

	require.Error(t, err)
	assert.Equal(t, apperror.CodeValidation, appErrCode(t, err))
}

// --- Example-based tests for JobService (PBT-10) ---

func setupJobService(t *testing.T) (*service.JobService, *fakeCompanyRepository, *fakeJobRepository, domain.CompanyProfile, domain.CompanyProfile) {
	t.Helper()
	companies := newFakeCompanyRepository()
	jobs := newFakeJobRepository()
	svc := service.NewJobService(jobs, companies)
	ctx := context.Background()

	companyA, err := companies.Upsert(ctx, domain.CompanyProfile{AccountID: "account-company-a", CompanyName: "Company A"})
	require.NoError(t, err)
	companyB, err := companies.Upsert(ctx, domain.CompanyProfile{AccountID: "account-company-b", CompanyName: "Company B"})
	require.NoError(t, err)

	return svc, companies, jobs, companyA, companyB
}

func TestJobCreate_RequiresExistingCompanyProfile(t *testing.T) {
	jobs := newFakeJobRepository()
	svc := service.NewJobService(jobs, newFakeCompanyRepository())

	_, err := svc.Create(context.Background(), service.CreateInput{CompanyAccountID: "account-without-profile", JobType: "Engineering"})

	require.Error(t, err)
	assert.Equal(t, apperror.CodeValidation, appErrCode(t, err))
}

func TestJobCreate_OpensAsPublished(t *testing.T) {
	svc, _, _, companyA, _ := setupJobService(t)

	posting, err := svc.Create(context.Background(), service.CreateInput{
		CompanyAccountID: companyA.AccountID,
		JobType:          "Engineering",
		Description:      "Backend internship",
	})

	require.NoError(t, err)
	assert.Equal(t, domain.JobStatusOpen, posting.Status, "newly created postings start open (US-C3)")
	assert.Equal(t, companyA.ID, posting.CompanyID)
}

func TestJobUpdate_OnlyOwningCompanyMayEdit(t *testing.T) {
	svc, _, _, companyA, companyB := setupJobService(t)
	ctx := context.Background()

	posting, err := svc.Create(ctx, service.CreateInput{CompanyAccountID: companyA.AccountID, JobType: "Engineering"})
	require.NoError(t, err)

	_, err = svc.Update(ctx, service.UpdateInput{CompanyAccountID: companyB.AccountID, JobID: posting.ID, JobType: "Sales"})
	require.Error(t, err, "company B must not be able to edit company A's posting")
	assert.Equal(t, apperror.CodeForbidden, appErrCode(t, err))

	updated, err := svc.Update(ctx, service.UpdateInput{CompanyAccountID: companyA.AccountID, JobID: posting.ID, JobType: "Sales"})
	require.NoError(t, err, "the owning company must be able to edit its own posting")
	assert.Equal(t, "Sales", updated.JobType)
}

func TestJobClose_OnlyOwningCompanyMayClose(t *testing.T) {
	svc, _, _, companyA, companyB := setupJobService(t)
	ctx := context.Background()

	posting, err := svc.Create(ctx, service.CreateInput{CompanyAccountID: companyA.AccountID, JobType: "Engineering"})
	require.NoError(t, err)

	_, err = svc.Close(ctx, companyB.AccountID, posting.ID)
	require.Error(t, err)
	assert.Equal(t, apperror.CodeForbidden, appErrCode(t, err))

	closed, err := svc.Close(ctx, companyA.AccountID, posting.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.JobStatusClosed, closed.Status)
	assert.True(t, !closed.IsOpen())
}

func TestJobListOwn_ReturnsOnlyOwnPostings(t *testing.T) {
	svc, _, _, companyA, companyB := setupJobService(t)
	ctx := context.Background()

	postingA, err := svc.Create(ctx, service.CreateInput{CompanyAccountID: companyA.AccountID, JobType: "Engineering"})
	require.NoError(t, err)
	_, err = svc.Create(ctx, service.CreateInput{CompanyAccountID: companyB.AccountID, JobType: "Sales"})
	require.NoError(t, err)

	postings, err := svc.ListOwn(ctx, companyA.AccountID)
	require.NoError(t, err)

	require.Len(t, postings, 1)
	assert.Equal(t, postingA.ID, postings[0].ID)
}
