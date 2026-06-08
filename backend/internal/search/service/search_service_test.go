package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/companyjob/domain"
	"backend/internal/search/service"
	"backend/internal/testutil/generators"
)

// fakeJobSearchRepository is an in-memory stand-in for the pgx-backed
// JobSearchRepository. Unlike the real repository (which filters to open
// postings at the query level via idx_job_postings_status), this fake
// returns ALL matching postings — open or closed — so that
// SearchService's own re-assertion of the "results are open postings only"
// invariant is genuinely exercised rather than trivially satisfied by the
// fake's behavior.
type fakeJobSearchRepository struct {
	postings []domain.JobPosting
}

func (f *fakeJobSearchRepository) Search(_ context.Context, criteria service.Criteria) ([]domain.JobPosting, error) {
	var result []domain.JobPosting
	for _, p := range f.postings {
		if criteria.JobType != "" && p.JobType != criteria.JobType {
			continue
		}
		if criteria.Location != "" && p.Location != criteria.Location {
			continue
		}
		result = append(result, p)
	}
	return result, nil
}

func (f *fakeJobSearchRepository) FindOpenByID(_ context.Context, id string) (domain.JobPosting, error) {
	for _, p := range f.postings {
		if p.ID == id && p.IsOpen() {
			return p, nil
		}
	}
	return domain.JobPosting{}, errPostingNotFound
}

var errPostingNotFound = errors.New("posting not found")

// --- Example-based tests (PBT-10) ---

func TestSearchJobs_FiltersByJobTypeAndLocation(t *testing.T) {
	repo := &fakeJobSearchRepository{postings: []domain.JobPosting{
		{ID: "job-1", JobType: "Engineering", Location: "Tokyo", Status: domain.JobStatusOpen},
		{ID: "job-2", JobType: "Sales", Location: "Tokyo", Status: domain.JobStatusOpen},
		{ID: "job-3", JobType: "Engineering", Location: "Osaka", Status: domain.JobStatusOpen},
	}}
	svc := service.NewSearchService(repo)

	results, err := svc.SearchJobs(context.Background(), service.Criteria{JobType: "Engineering", Location: "Tokyo"})

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "job-1", results[0].ID)
}

func TestSearchJobs_ExcludesClosedPostings(t *testing.T) {
	repo := &fakeJobSearchRepository{postings: []domain.JobPosting{
		{ID: "job-open", JobType: "Engineering", Status: domain.JobStatusOpen},
		{ID: "job-closed", JobType: "Engineering", Status: domain.JobStatusClosed},
	}}
	svc := service.NewSearchService(repo)

	results, err := svc.SearchJobs(context.Background(), service.Criteria{JobType: "Engineering"})

	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, "job-open", results[0].ID)
}

func TestGetJobDetail_ClosedPostingNotFound(t *testing.T) {
	repo := &fakeJobSearchRepository{postings: []domain.JobPosting{
		{ID: "job-closed", Status: domain.JobStatusClosed},
	}}
	svc := service.NewSearchService(repo)

	_, err := svc.GetJobDetail(context.Background(), "job-closed")

	require.Error(t, err, "closed postings must not be viewable through Search detail (business-rules.md §6)")
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_SearchResultsAreSubsetOfOpenPostings asserts the
// "search results are always a subset of open postings" invariant
// (search_service.go's documented PBT-03 property): no matter what
// criteria are supplied or what mix of open/closed postings exist,
// SearchJobs never returns a closed posting, and every returned posting
// is drawn from the underlying data set.
func TestProperty_SearchResultsAreSubsetOfOpenPostings(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		postings := rapid.SliceOfN(rapid.Custom(generators.JobPosting), 0, 12).Draw(t, "postings")
		repo := &fakeJobSearchRepository{postings: postings}
		svc := service.NewSearchService(repo)

		criteria := service.Criteria{
			JobType:  rapid.SampledFrom([]string{"", "Engineering", "Sales", "Marketing"}).Draw(t, "job_type"),
			Location: rapid.SampledFrom([]string{"", "Tokyo", "Osaka", "Remote"}).Draw(t, "location"),
		}

		known := make(map[string]domain.JobPosting, len(postings))
		for _, p := range postings {
			known[p.ID] = p
		}

		results, err := svc.SearchJobs(context.Background(), criteria)
		if err != nil {
			t.Fatalf("SearchJobs must not fail for valid criteria: %v", err)
		}

		for _, r := range results {
			original, ok := known[r.ID]
			if !ok {
				t.Fatalf("result %q is not drawn from the underlying postings", r.ID)
			}
			if !r.IsOpen() {
				t.Fatalf("result %q is closed — search results must only ever contain open postings", r.ID)
			}
			if original.Status != domain.JobStatusOpen {
				t.Fatalf("result %q corresponds to a posting that was closed in the source data", r.ID)
			}
		}
	})
}
