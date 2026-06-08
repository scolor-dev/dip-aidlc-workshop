// Package service implements the Application module's business logic:
// submitting applications (US-S6), tracking status (US-S7), and managing
// applicants and selection status from the company side
// (US-C5, US-C6, US-C7), per business-rules.md §2-3 and
// business-logic-model.md §ApplicationSubmissionService / §ApplicationStatusUpdateService.
package service

import (
	"context"
	"errors"
	"time"

	companydomain "backend/internal/companyjob/domain"
	"backend/internal/application/domain"
	"backend/internal/notification"
	"backend/internal/platform/apperror"
	studentdomain "backend/internal/studentprofile/domain"
)

// ErrNotFound is returned by repositories when a record does not exist.
var ErrNotFound = errors.New("record not found")

// ErrDuplicate is returned when an application for the same
// (student, job) pair already exists.
var ErrDuplicate = errors.New("duplicate application")

// ApplicationRepository persists and retrieves Application records,
// including their status change history.
type ApplicationRepository interface {
	Create(ctx context.Context, app domain.Application) (domain.Application, error)
	FindByID(ctx context.Context, id string) (domain.Application, error)
	FindByStudentAndJob(ctx context.Context, studentID, jobID string) (domain.Application, error)
	ListByStudentID(ctx context.Context, studentID string) ([]domain.Application, error)
	ListByJobID(ctx context.Context, jobID string) ([]domain.Application, error)
	AppendStatusChange(ctx context.Context, applicationID string, newStatus domain.Status, record domain.StatusChangeRecord) (domain.Application, error)
}

// StudentProfileLookup is the narrow read-side dependency on StudentProfile
// that Application needs: resolving the profile owned by an account, and
// loading a profile by its own ID (for US-C6 "applicant profile viewing").
type StudentProfileLookup interface {
	FindByAccountID(ctx context.Context, accountID string) (studentdomain.StudentProfile, error)
	FindByID(ctx context.Context, id string) (studentdomain.StudentProfile, error)
}

// JobLookup is the narrow read-side dependency on CompanyJob that
// Application needs: resolving postings and verifying company ownership.
type JobLookup interface {
	FindByID(ctx context.Context, id string) (companydomain.JobPosting, error)
}

// CompanyLookup resolves company profiles either by the owning account
// (for the "own postings only" authorization check) or by the profile's
// own ID (to resolve the notification recipient from a job posting's
// CompanyID — which references company_profiles, not accounts).
type CompanyLookup interface {
	FindByAccountID(ctx context.Context, accountID string) (companydomain.CompanyProfile, error)
	FindByID(ctx context.Context, id string) (companydomain.CompanyProfile, error)
}

// ApplicationService implements application submission, status tracking
// and the company-side applicant management flows.
type ApplicationService struct {
	applications ApplicationRepository
	students     StudentProfileLookup
	jobs         JobLookup
	companies    CompanyLookup
	notifier     notification.Publisher
	now          func() time.Time
}

// NewApplicationService builds an ApplicationService.
func NewApplicationService(
	applications ApplicationRepository,
	students StudentProfileLookup,
	jobs JobLookup,
	companies CompanyLookup,
	notifier notification.Publisher,
) *ApplicationService {
	return &ApplicationService{
		applications: applications,
		students:     students,
		jobs:         jobs,
		companies:    companies,
		notifier:     notifier,
		now:          time.Now,
	}
}

// Submit creates a new application from a student to a job posting
// (US-S6), enforcing:
//   - the profile-completeness precondition (business-rules.md §1)
//   - the duplicate-application invariant: at most one application per
//     (student, job) pair may ever exist (business-rules.md §2, PBT-03)
//
// On success, it publishes a NewApplicationReceived notification to the
// posting's owning company (business-rules.md §5).
func (s *ApplicationService) Submit(ctx context.Context, studentAccountID, jobID string) (domain.Application, error) {
	student, err := s.students.FindByAccountID(ctx, studentAccountID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeValidation, "complete your student profile before applying")
	}

	job, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeNotFound, "job posting not found")
	}

	if _, err := s.applications.FindByStudentAndJob(ctx, student.ID, job.ID); err == nil {
		return domain.Application{}, apperror.New(apperror.CodeConflict, "you have already applied to this job posting")
	} else if !errors.Is(err, ErrNotFound) {
		return domain.Application{}, apperror.Wrap(apperror.CodeInternal, "failed to check for duplicate application", err)
	}

	created, err := s.applications.Create(ctx, domain.Application{
		StudentID: student.ID,
		JobID:     job.ID,
		Status:    domain.StatusApplied,
	})
	if err != nil {
		return domain.Application{}, apperror.Wrap(apperror.CodeInternal, "failed to submit application", err)
	}

	s.notifier.Publish(ctx, notification.Event{
		Type: notification.EventNewApplicationReceived,
		TargetAccountResolver: func(ctx context.Context) (string, error) {
			company, err := s.companyAccountFor(ctx, job.CompanyID)
			if err != nil {
				return "", err
			}
			return company, nil
		},
		Context: map[string]any{
			"application_id": created.ID,
			"job_id":         job.ID,
		},
	})

	return created, nil
}

// ListForStudent returns all applications submitted by a student (US-S7).
func (s *ApplicationService) ListForStudent(ctx context.Context, studentAccountID string) ([]domain.Application, error) {
	student, err := s.students.FindByAccountID(ctx, studentAccountID)
	if err != nil {
		return nil, apperror.New(apperror.CodeNotFound, "student profile not found")
	}

	apps, err := s.applications.ListByStudentID(ctx, student.ID)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to list applications", err)
	}
	return apps, nil
}

// ListApplicantsForJob returns all applications received for a job posting
// (US-C5), enforcing that only the owning company may view them.
func (s *ApplicationService) ListApplicantsForJob(ctx context.Context, companyAccountID, jobID string) ([]domain.Application, error) {
	if _, err := s.ownedJob(ctx, companyAccountID, jobID); err != nil {
		return nil, err
	}

	apps, err := s.applications.ListByJobID(ctx, jobID)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to list applicants", err)
	}
	return apps, nil
}

// GetApplicantProfile returns the student profile of an applicant (US-C6),
// enforcing that the requesting company owns the job posting being applied to.
func (s *ApplicationService) GetApplicantProfile(ctx context.Context, companyAccountID, applicationID string) (studentdomain.StudentProfile, error) {
	app, err := s.applicationOwnedByCompany(ctx, companyAccountID, applicationID)
	if err != nil {
		return studentdomain.StudentProfile{}, err
	}

	profile, err := s.students.FindByID(ctx, app.StudentID)
	if err != nil {
		return studentdomain.StudentProfile{}, apperror.Wrap(apperror.CodeInternal, "failed to load applicant profile", err)
	}
	return profile, nil
}

// UpdateStatusByCompany transitions an application's status as initiated
// by the owning company (US-C7): Applied -> InReview -> Offered/Rejected.
// It records the transition in StatusHistory and publishes an
// ApplicationStatusChanged notification to the student.
func (s *ApplicationService) UpdateStatusByCompany(ctx context.Context, companyAccountID, applicationID string, to domain.Status) (domain.Application, error) {
	app, err := s.applicationOwnedByCompany(ctx, companyAccountID, applicationID)
	if err != nil {
		return domain.Application{}, err
	}

	updated, err := s.transition(ctx, app, to, domain.ActorCompany)
	if err != nil {
		return domain.Application{}, err
	}

	s.notifier.Publish(ctx, notification.Event{
		Type: notification.EventApplicationStatusChanged,
		TargetAccountResolver: func(ctx context.Context) (string, error) {
			student, err := s.students.FindByID(ctx, updated.StudentID)
			if err != nil {
				return "", err
			}
			return student.AccountID, nil
		},
		Context: map[string]any{
			"application_id": updated.ID,
			"new_status":     string(updated.Status),
		},
	})

	return updated, nil
}

// Withdraw lets a student withdraw their own application at any time
// before it reaches a final state (US-S7). Per business-rules.md §5,
// student-initiated withdrawals do not trigger a notification.
func (s *ApplicationService) Withdraw(ctx context.Context, studentAccountID, applicationID string) (domain.Application, error) {
	student, err := s.students.FindByAccountID(ctx, studentAccountID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeNotFound, "student profile not found")
	}

	app, err := s.applications.FindByID(ctx, applicationID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeNotFound, "application not found")
	}
	if app.StudentID != student.ID {
		return domain.Application{}, apperror.New(apperror.CodeForbidden, "you may only withdraw your own applications")
	}

	return s.transition(ctx, app, domain.StatusWithdrawn, domain.ActorStudent)
}

// transition validates and applies a single status change, recording it in
// StatusHistory. It is the single enforcement point for the
// "status only moves along the documented lifecycle" invariant (PBT-03):
// every persisted change passes through domain.CanTransition.
func (s *ApplicationService) transition(ctx context.Context, app domain.Application, to domain.Status, actor domain.Actor) (domain.Application, error) {
	if !domain.CanTransition(app.Status, to, actor) {
		return domain.Application{}, apperror.New(apperror.CodeValidation, "this status transition is not allowed")
	}

	updated, err := s.applications.AppendStatusChange(ctx, app.ID, to, domain.StatusChangeRecord{
		FromStatus: app.Status,
		ToStatus:   to,
		ChangedAt:  s.now(),
		ChangedBy:  actor,
	})
	if err != nil {
		return domain.Application{}, apperror.Wrap(apperror.CodeInternal, "failed to update application status", err)
	}
	return updated, nil
}

func (s *ApplicationService) applicationOwnedByCompany(ctx context.Context, companyAccountID, applicationID string) (domain.Application, error) {
	app, err := s.applications.FindByID(ctx, applicationID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeNotFound, "application not found")
	}

	job, err := s.jobs.FindByID(ctx, app.JobID)
	if err != nil {
		return domain.Application{}, apperror.Wrap(apperror.CodeInternal, "failed to load job posting for application", err)
	}

	company, err := s.companies.FindByAccountID(ctx, companyAccountID)
	if err != nil {
		return domain.Application{}, apperror.New(apperror.CodeForbidden, "you may only manage applications to your own job postings")
	}

	if job.CompanyID != company.ID {
		return domain.Application{}, apperror.New(apperror.CodeForbidden, "you may only manage applications to your own job postings")
	}

	return app, nil
}

func (s *ApplicationService) ownedJob(ctx context.Context, companyAccountID, jobID string) (companydomain.JobPosting, error) {
	job, err := s.jobs.FindByID(ctx, jobID)
	if err != nil {
		return companydomain.JobPosting{}, apperror.New(apperror.CodeNotFound, "job posting not found")
	}

	company, err := s.companies.FindByAccountID(ctx, companyAccountID)
	if err != nil || job.CompanyID != company.ID {
		return companydomain.JobPosting{}, apperror.New(apperror.CodeForbidden, "you may only view applicants for your own job postings")
	}

	return job, nil
}

func (s *ApplicationService) companyAccountFor(ctx context.Context, companyID string) (string, error) {
	company, err := s.companies.FindByID(ctx, companyID)
	if err != nil {
		return "", err
	}
	return company.AccountID, nil
}
