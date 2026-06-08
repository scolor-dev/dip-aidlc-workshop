// Package service implements the Search module's business logic: searching
// open job postings (US-S3) and viewing posting details (US-S5), per
// business-logic-model.md §JobDiscoveryService.
package service

import (
	"context"

	"backend/internal/companyjob/domain"
	"backend/internal/platform/apperror"
)

// JobSearchRepository performs filtered queries over job postings. It is
// implemented by the repository layer with direct SQL queries — no caching
// layer, per nfr-design-patterns.md §3.
type JobSearchRepository interface {
	Search(ctx context.Context, criteria Criteria) ([]domain.JobPosting, error)
	FindOpenByID(ctx context.Context, id string) (domain.JobPosting, error)
}

// Criteria carries the optional filters a student may apply when
// searching for job postings (US-S3).
type Criteria struct {
	Keyword  string
	JobType  string
	Location string
}

// SearchService implements job search and detail viewing. Every result it
// returns is guaranteed to be an open posting — the "search results are a
// subset of open postings" invariant (PBT-03) is enforced at the
// repository query level (idx_job_postings_status) and re-asserted here.
type SearchService struct {
	repo JobSearchRepository
}

// NewSearchService builds a SearchService.
func NewSearchService(repo JobSearchRepository) *SearchService {
	return &SearchService{repo: repo}
}

// SearchJobs returns open job postings matching the given criteria (US-S3).
func (s *SearchService) SearchJobs(ctx context.Context, criteria Criteria) ([]domain.JobPosting, error) {
	postings, err := s.repo.Search(ctx, criteria)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to search job postings", err)
	}

	open := make([]domain.JobPosting, 0, len(postings))
	for _, p := range postings {
		if p.IsOpen() {
			open = append(open, p)
		}
	}
	return open, nil
}

// GetJobDetail returns the detail of a single open job posting (US-S5).
// Closed postings are not viewable through Search/discovery flows.
func (s *SearchService) GetJobDetail(ctx context.Context, jobID string) (domain.JobPosting, error) {
	posting, err := s.repo.FindOpenByID(ctx, jobID)
	if err != nil {
		return domain.JobPosting{}, apperror.New(apperror.CodeNotFound, "job posting not found")
	}
	return posting, nil
}
