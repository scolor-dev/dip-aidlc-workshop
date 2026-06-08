package service

import (
	"context"
	"errors"

	"backend/internal/companyjob/domain"
	"backend/internal/platform/apperror"
)

// JobRepository persists and retrieves JobPosting records.
type JobRepository interface {
	Create(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error)
	Update(ctx context.Context, posting domain.JobPosting) (domain.JobPosting, error)
	FindByID(ctx context.Context, id string) (domain.JobPosting, error)
	ListByCompanyID(ctx context.Context, companyID string) ([]domain.JobPosting, error)
}

// JobService implements job posting registration, editing and closing
// (US-C3, US-C4), and is the source of truth for posting ownership checks
// used by Application (US-C5/US-C6/US-C7 authorization).
type JobService struct {
	jobs      JobRepository
	companies CompanyRepository
}

// NewJobService builds a JobService.
func NewJobService(jobs JobRepository, companies CompanyRepository) *JobService {
	return &JobService{jobs: jobs, companies: companies}
}

// CreateInput carries the fields required to register a new job posting.
type CreateInput struct {
	CompanyAccountID string
	JobType          string
	Description      string
	Conditions       domain.JobConditions
	Location         string
}

// Create registers a new job posting, owned by the company profile linked
// to the authenticated company account (US-C3).
func (s *JobService) Create(ctx context.Context, in CreateInput) (domain.JobPosting, error) {
	company, err := s.companyByAccount(ctx, in.CompanyAccountID)
	if err != nil {
		return domain.JobPosting{}, err
	}
	if in.JobType == "" {
		return domain.JobPosting{}, apperror.New(apperror.CodeValidation, "job_type is required")
	}

	created, err := s.jobs.Create(ctx, domain.JobPosting{
		CompanyID:   company.ID,
		JobType:     in.JobType,
		Description: in.Description,
		Conditions:  in.Conditions,
		Location:    in.Location,
		Status:      domain.JobStatusOpen,
	})
	if err != nil {
		return domain.JobPosting{}, apperror.Wrap(apperror.CodeInternal, "failed to create job posting", err)
	}
	return created, nil
}

// UpdateInput carries the editable fields of an existing job posting.
type UpdateInput struct {
	CompanyAccountID string
	JobID            string
	JobType          string
	Description      string
	Conditions       domain.JobConditions
	Location         string
}

// Update edits an existing job posting (US-C4), enforcing that only the
// owning company may modify it.
func (s *JobService) Update(ctx context.Context, in UpdateInput) (domain.JobPosting, error) {
	posting, err := s.ownedPosting(ctx, in.CompanyAccountID, in.JobID)
	if err != nil {
		return domain.JobPosting{}, err
	}

	posting.JobType = in.JobType
	posting.Description = in.Description
	posting.Conditions = in.Conditions
	posting.Location = in.Location

	updated, err := s.jobs.Update(ctx, posting)
	if err != nil {
		return domain.JobPosting{}, apperror.Wrap(apperror.CodeInternal, "failed to update job posting", err)
	}
	return updated, nil
}

// Close marks a job posting as closed (US-C4: "公開停止"). Closed postings
// are excluded from Search/Recommendation results but existing applications
// are preserved (business-rules.md §6).
func (s *JobService) Close(ctx context.Context, companyAccountID, jobID string) (domain.JobPosting, error) {
	posting, err := s.ownedPosting(ctx, companyAccountID, jobID)
	if err != nil {
		return domain.JobPosting{}, err
	}

	posting.Status = domain.JobStatusClosed

	updated, err := s.jobs.Update(ctx, posting)
	if err != nil {
		return domain.JobPosting{}, apperror.Wrap(apperror.CodeInternal, "failed to close job posting", err)
	}
	return updated, nil
}

// Get returns a job posting by ID (used by Search/Recommendation/Application
// for detail lookups — US-S5).
func (s *JobService) Get(ctx context.Context, jobID string) (domain.JobPosting, error) {
	posting, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.JobPosting{}, apperror.New(apperror.CodeNotFound, "job posting not found")
		}
		return domain.JobPosting{}, apperror.Wrap(apperror.CodeInternal, "failed to load job posting", err)
	}
	return posting, nil
}

// ListOwn returns all job postings owned by the authenticated company
// (used by the company's posting management screens).
func (s *JobService) ListOwn(ctx context.Context, companyAccountID string) ([]domain.JobPosting, error) {
	company, err := s.companyByAccount(ctx, companyAccountID)
	if err != nil {
		return nil, err
	}

	postings, err := s.jobs.ListByCompanyID(ctx, company.ID)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to list job postings", err)
	}
	return postings, nil
}

func (s *JobService) companyByAccount(ctx context.Context, accountID string) (domain.CompanyProfile, error) {
	company, err := s.companies.FindByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.CompanyProfile{}, apperror.New(apperror.CodeValidation, "company profile must be created before managing job postings")
		}
		return domain.CompanyProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to load company profile", err)
	}
	return company, nil
}

// ownedPosting loads a posting and verifies that it belongs to the company
// linked to companyAccountID — the resource-level authorization check
// decided in nfr-design-patterns.md §4 ("自社の求人のみ編集可能").
func (s *JobService) ownedPosting(ctx context.Context, companyAccountID, jobID string) (domain.JobPosting, error) {
	company, err := s.companyByAccount(ctx, companyAccountID)
	if err != nil {
		return domain.JobPosting{}, err
	}

	posting, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.JobPosting{}, apperror.New(apperror.CodeNotFound, "job posting not found")
		}
		return domain.JobPosting{}, apperror.Wrap(apperror.CodeInternal, "failed to load job posting", err)
	}

	if posting.CompanyID != company.ID {
		return domain.JobPosting{}, apperror.New(apperror.CodeForbidden, "you may only manage your own job postings")
	}

	return posting, nil
}
