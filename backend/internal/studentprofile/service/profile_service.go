// Package service implements the StudentProfile module's business logic:
// creating/editing a student's profile (US-S2) and the profile-completeness
// rule shared with Application and Recommendation, per
// business-rules.md §1 and business-logic-model.md §StudentProfile.
package service

import (
	"context"
	"errors"

	"backend/internal/platform/apperror"
	"backend/internal/studentprofile/domain"
)

// ErrNotFound is returned by the repository when no profile exists for an account.
var ErrNotFound = errors.New("student profile not found")

// ProfileRepository persists and retrieves StudentProfile records.
type ProfileRepository interface {
	Upsert(ctx context.Context, profile domain.StudentProfile) (domain.StudentProfile, error)
	FindByAccountID(ctx context.Context, accountID string) (domain.StudentProfile, error)
}

// ProfileService implements profile creation/editing and the
// profile-completeness check used by Application and Recommendation.
type ProfileService struct {
	profiles ProfileRepository
}

// NewProfileService builds a ProfileService.
func NewProfileService(profiles ProfileRepository) *ProfileService {
	return &ProfileService{profiles: profiles}
}

// SaveInput carries the editable fields of a student profile.
type SaveInput struct {
	AccountID         string
	BasicInfo         domain.BasicInfo
	SelfIntroduction  string
	Skills            []string
	DesiredConditions domain.DesiredConditions
}

// Save creates the profile if it does not yet exist, or updates it
// in place otherwise (US-S2: "create or edit" is a single operation).
func (s *ProfileService) Save(ctx context.Context, in SaveInput) (domain.StudentProfile, error) {
	if in.AccountID == "" {
		return domain.StudentProfile{}, apperror.New(apperror.CodeValidation, "account_id is required")
	}

	saved, err := s.profiles.Upsert(ctx, domain.StudentProfile{
		AccountID:         in.AccountID,
		BasicInfo:         in.BasicInfo,
		SelfIntroduction:  in.SelfIntroduction,
		Skills:            in.Skills,
		DesiredConditions: in.DesiredConditions,
	})
	if err != nil {
		return domain.StudentProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to save student profile", err)
	}

	return saved, nil
}

// Get returns the profile owned by the given account.
func (s *ProfileService) Get(ctx context.Context, accountID string) (domain.StudentProfile, error) {
	profile, err := s.profiles.FindByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.StudentProfile{}, apperror.New(apperror.CodeNotFound, "student profile not found")
		}
		return domain.StudentProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to load student profile", err)
	}
	return profile, nil
}

// IsComplete implements the profile-completeness invariant from
// business-rules.md §1: a profile is "complete" if and only if any record
// has been saved for the account — there is no field-level requirement.
//
// This is consumed as a precondition by Application.SubmitApplication and
// Recommendation.GetRecommendedJobs.
func (s *ProfileService) IsComplete(ctx context.Context, accountID string) (bool, error) {
	_, err := s.profiles.FindByAccountID(ctx, accountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return false, nil
		}
		return false, apperror.Wrap(apperror.CodeInternal, "failed to check student profile", err)
	}
	return true, nil
}
