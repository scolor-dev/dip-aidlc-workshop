// Package service implements the CompanyJob module's business logic:
// company profile management (US-C2) and job posting management
// (US-C3, US-C4), per business-logic-model.md §CompanyJob.
package service

import (
	"context"
	"errors"

	"backend/internal/companyjob/domain"
	"backend/internal/platform/apperror"
)

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

// CompanyRepository persists and retrieves CompanyProfile records.
type CompanyRepository interface {
	Upsert(ctx context.Context, profile domain.CompanyProfile) (domain.CompanyProfile, error)
	FindByAccountID(ctx context.Context, accountID string) (domain.CompanyProfile, error)
	FindByID(ctx context.Context, id string) (domain.CompanyProfile, error)
}

// CompanyService implements company profile creation/editing (US-C2).
type CompanyService struct {
	companies CompanyRepository
}

// NewCompanyService builds a CompanyService.
func NewCompanyService(companies CompanyRepository) *CompanyService {
	return &CompanyService{companies: companies}
}

// SaveCompanyInput carries the editable fields of a company profile.
type SaveCompanyInput struct {
	AccountID           string
	CompanyName         string
	BusinessDescription string
	Culture             string
	Size                string
}

// SaveProfile creates the company profile if it does not yet exist, or
// updates it in place otherwise (US-C2: "create or edit" is a single operation).
func (s *CompanyService) SaveProfile(ctx context.Context, in SaveCompanyInput) (domain.CompanyProfile, error) {
	if in.AccountID == "" {
		return domain.CompanyProfile{}, apperror.New(apperror.CodeValidation, "account_id is required")
	}
	if in.CompanyName == "" {
		return domain.CompanyProfile{}, apperror.New(apperror.CodeValidation, "company_name is required")
	}

	saved, err := s.companies.Upsert(ctx, domain.CompanyProfile{
		AccountID:           in.AccountID,
		CompanyName:         in.CompanyName,
		BusinessDescription: in.BusinessDescription,
		Culture:             in.Culture,
		Size:                in.Size,
	})
	if err != nil {
		return domain.CompanyProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to save company profile", err)
	}
	return saved, nil
}

// GetProfile returns the company profile owned by the given account.
func (s *CompanyService) GetProfile(ctx context.Context, accountID string) (domain.CompanyProfile, error) {
	profile, err := s.companies.FindByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.CompanyProfile{}, apperror.New(apperror.CodeNotFound, "company profile not found")
		}
		return domain.CompanyProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to load company profile", err)
	}
	return profile, nil
}
