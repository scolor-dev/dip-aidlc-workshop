package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	appdomain "backend/internal/application/domain"
	"backend/internal/application/service"
	companydomain "backend/internal/companyjob/domain"
	"backend/internal/notification"
	"backend/internal/platform/apperror"
	studentdomain "backend/internal/studentprofile/domain"
	"backend/internal/testutil/generators"
)

// --- Fakes implementing the narrow interfaces ApplicationService depends on ---

type fakeApplicationRepository struct {
	mu     sync.Mutex
	byID   map[string]appdomain.Application
	nextID int
}

func newFakeApplicationRepository() *fakeApplicationRepository {
	return &fakeApplicationRepository{byID: map[string]appdomain.Application{}}
}

func (f *fakeApplicationRepository) Create(_ context.Context, app appdomain.Application) (appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	app.ID = "application-" + itoa(f.nextID)
	f.byID[app.ID] = app
	return app, nil
}

func (f *fakeApplicationRepository) FindByID(_ context.Context, id string) (appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.byID[id]
	if !ok {
		return appdomain.Application{}, service.ErrNotFound
	}
	return app, nil
}

func (f *fakeApplicationRepository) FindByStudentAndJob(_ context.Context, studentID, jobID string) (appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, app := range f.byID {
		if app.StudentID == studentID && app.JobID == jobID {
			return app, nil
		}
	}
	return appdomain.Application{}, service.ErrNotFound
}

func (f *fakeApplicationRepository) ListByStudentID(_ context.Context, studentID string) ([]appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result []appdomain.Application
	for _, app := range f.byID {
		if app.StudentID == studentID {
			result = append(result, app)
		}
	}
	return result, nil
}

func (f *fakeApplicationRepository) ListByJobID(_ context.Context, jobID string) ([]appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result []appdomain.Application
	for _, app := range f.byID {
		if app.JobID == jobID {
			result = append(result, app)
		}
	}
	return result, nil
}

func (f *fakeApplicationRepository) AppendStatusChange(_ context.Context, applicationID string, newStatus appdomain.Status, record appdomain.StatusChangeRecord) (appdomain.Application, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	app, ok := f.byID[applicationID]
	if !ok {
		return appdomain.Application{}, service.ErrNotFound
	}
	app.Status = newStatus
	app.StatusHistory = append(app.StatusHistory, record)
	f.byID[applicationID] = app
	return app, nil
}

type fakeStudentProfileLookup struct {
	byAccountID map[string]studentdomain.StudentProfile
	byID        map[string]studentdomain.StudentProfile
}

func newFakeStudentProfileLookup() *fakeStudentProfileLookup {
	return &fakeStudentProfileLookup{byAccountID: map[string]studentdomain.StudentProfile{}, byID: map[string]studentdomain.StudentProfile{}}
}

func (f *fakeStudentProfileLookup) add(profile studentdomain.StudentProfile) {
	f.byAccountID[profile.AccountID] = profile
	f.byID[profile.ID] = profile
}

func (f *fakeStudentProfileLookup) FindByAccountID(_ context.Context, accountID string) (studentdomain.StudentProfile, error) {
	profile, ok := f.byAccountID[accountID]
	if !ok {
		return studentdomain.StudentProfile{}, errors.New("student profile not found")
	}
	return profile, nil
}

func (f *fakeStudentProfileLookup) FindByID(_ context.Context, id string) (studentdomain.StudentProfile, error) {
	profile, ok := f.byID[id]
	if !ok {
		return studentdomain.StudentProfile{}, errors.New("student profile not found")
	}
	return profile, nil
}

type fakeJobLookup struct {
	byID map[string]companydomain.JobPosting
}

func (f *fakeJobLookup) FindByID(_ context.Context, id string) (companydomain.JobPosting, error) {
	job, ok := f.byID[id]
	if !ok {
		return companydomain.JobPosting{}, errors.New("job posting not found")
	}
	return job, nil
}

type fakeCompanyLookup struct {
	byAccountID map[string]companydomain.CompanyProfile
	byID        map[string]companydomain.CompanyProfile
}

func newFakeCompanyLookup() *fakeCompanyLookup {
	return &fakeCompanyLookup{byAccountID: map[string]companydomain.CompanyProfile{}, byID: map[string]companydomain.CompanyProfile{}}
}

func (f *fakeCompanyLookup) add(profile companydomain.CompanyProfile) {
	f.byAccountID[profile.AccountID] = profile
	f.byID[profile.ID] = profile
}

func (f *fakeCompanyLookup) FindByAccountID(_ context.Context, accountID string) (companydomain.CompanyProfile, error) {
	profile, ok := f.byAccountID[accountID]
	if !ok {
		return companydomain.CompanyProfile{}, errors.New("company profile not found")
	}
	return profile, nil
}

func (f *fakeCompanyLookup) FindByID(_ context.Context, id string) (companydomain.CompanyProfile, error) {
	profile, ok := f.byID[id]
	if !ok {
		return companydomain.CompanyProfile{}, errors.New("company profile not found")
	}
	return profile, nil
}

// fakeNotifier records published events without delivering them —
// Application only needs to know that publishing was attempted.
type fakeNotifier struct {
	mu     sync.Mutex
	events []notification.Event
}

func (f *fakeNotifier) Publish(ctx context.Context, event notification.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if event.TargetAccountResolver != nil {
		_, _ = event.TargetAccountResolver(ctx)
	}
	f.events = append(f.events, event)
}

func (f *fakeNotifier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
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

// fixture wires up an ApplicationService with one student (complete
// profile) and one company with one open job posting.
type fixture struct {
	svc          *service.ApplicationService
	applications *fakeApplicationRepository
	notifier     *fakeNotifier
	student      studentdomain.StudentProfile
	job          companydomain.JobPosting
	company      companydomain.CompanyProfile
}

func newFixture() fixture {
	applications := newFakeApplicationRepository()
	students := newFakeStudentProfileLookup()
	companies := newFakeCompanyLookup()
	notifier := &fakeNotifier{}

	student := studentdomain.StudentProfile{ID: "profile-1", AccountID: "account-student-1"}
	students.add(student)

	company := companydomain.CompanyProfile{ID: "company-1", AccountID: "account-company-1"}
	companies.add(company)

	job := companydomain.JobPosting{ID: "job-1", CompanyID: company.ID, Status: companydomain.JobStatusOpen}
	jobs := &fakeJobLookup{byID: map[string]companydomain.JobPosting{job.ID: job}}

	svc := service.NewApplicationService(applications, students, jobs, companies, notifier)
	return fixture{svc: svc, applications: applications, notifier: notifier, student: student, job: job, company: company}
}

// --- Example-based tests (PBT-10) ---

func TestSubmit_Success_PublishesNotificationToCompany(t *testing.T) {
	f := newFixture()

	app, err := f.svc.Submit(context.Background(), f.student.AccountID, f.job.ID)

	require.NoError(t, err)
	assert.Equal(t, appdomain.StatusApplied, app.Status)
	assert.Equal(t, 1, f.notifier.count(), "submitting must publish exactly one NewApplicationReceived event")
	assert.Equal(t, notification.EventNewApplicationReceived, f.notifier.events[0].Type)
}

func TestSubmit_RejectsDuplicateApplication(t *testing.T) {
	f := newFixture()
	ctx := context.Background()

	_, err := f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
	require.NoError(t, err)

	_, err = f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeConflict, appErr.Code)
}

func TestSubmit_RequiresCompleteProfile(t *testing.T) {
	applications := newFakeApplicationRepository()
	students := newFakeStudentProfileLookup() // no profile registered
	companies := newFakeCompanyLookup()
	jobs := &fakeJobLookup{byID: map[string]companydomain.JobPosting{"job-1": {ID: "job-1", Status: companydomain.JobStatusOpen}}}
	svc := service.NewApplicationService(applications, students, jobs, companies, &fakeNotifier{})

	_, err := svc.Submit(context.Background(), "account-without-profile", "job-1")

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeValidation, appErr.Code)
}

func TestUpdateStatusByCompany_OnlyOwningCompanyMayTransition(t *testing.T) {
	f := newFixture()
	ctx := context.Background()

	app, err := f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
	require.NoError(t, err)

	_, err = f.svc.UpdateStatusByCompany(ctx, "account-someone-else", app.ID, appdomain.StatusInReview)
	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeForbidden, appErr.Code)

	updated, err := f.svc.UpdateStatusByCompany(ctx, f.company.AccountID, app.ID, appdomain.StatusInReview)
	require.NoError(t, err)
	assert.Equal(t, appdomain.StatusInReview, updated.Status)
	assert.Equal(t, 2, f.notifier.count(), "submission + status change must each publish a notification")
}

func TestUpdateStatusByCompany_RejectsInvalidTransition(t *testing.T) {
	f := newFixture()
	ctx := context.Background()

	app, err := f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
	require.NoError(t, err)

	_, err = f.svc.UpdateStatusByCompany(ctx, f.company.AccountID, app.ID, appdomain.StatusOffered)
	require.Error(t, err, "cannot skip from applied directly to offered")
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeValidation, appErr.Code)
}

func TestWithdraw_OnlyOwnApplication(t *testing.T) {
	f := newFixture()
	ctx := context.Background()

	app, err := f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
	require.NoError(t, err)

	_, err = f.svc.Withdraw(ctx, "account-someone-else-student", app.ID)
	require.Error(t, err)

	withdrawn, err := f.svc.Withdraw(ctx, f.student.AccountID, app.ID)
	require.NoError(t, err)
	assert.Equal(t, appdomain.StatusWithdrawn, withdrawn.Status)
	assert.True(t, withdrawn.Status.IsFinal())
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_DuplicateApplicationPrevented asserts the
// "at most one application per (student, job) pair" invariant
// (business-rules.md §2, documented at ApplicationService.Submit): for
// arbitrary sequences of Submit calls mixing students and jobs, a second
// Submit for the same (student, job) pair always fails with CodeConflict,
// while distinct pairs always succeed — and the persisted set never
// contains duplicates.
func TestProperty_DuplicateApplicationPrevented(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		applications := newFakeApplicationRepository()
		students := newFakeStudentProfileLookup()
		companies := newFakeCompanyLookup()
		notifier := &fakeNotifier{}

		studentIDs := []string{"account-student-a", "account-student-b"}
		for _, id := range studentIDs {
			students.add(studentdomain.StudentProfile{ID: "profile-" + id, AccountID: id})
		}

		company := companydomain.CompanyProfile{ID: "company-1", AccountID: "account-company-1"}
		companies.add(company)

		jobIDs := []string{"job-x", "job-y"}
		jobsByID := map[string]companydomain.JobPosting{}
		for _, id := range jobIDs {
			jobsByID[id] = companydomain.JobPosting{ID: id, CompanyID: company.ID, Status: companydomain.JobStatusOpen}
		}
		jobs := &fakeJobLookup{byID: jobsByID}

		svc := service.NewApplicationService(applications, students, jobs, companies, notifier)
		ctx := context.Background()

		type pair struct{ studentAccount, jobID string }
		seenSuccess := map[pair]bool{}

		callCount := rapid.IntRange(1, 8).Draw(t, "call_count")
		for i := 0; i < callCount; i++ {
			studentAccount := rapid.SampledFrom(studentIDs).Draw(t, "student_account")
			jobID := rapid.SampledFrom(jobIDs).Draw(t, "job_id")
			p := pair{studentAccount, jobID}

			_, err := svc.Submit(ctx, studentAccount, jobID)

			if seenSuccess[p] {
				if err == nil {
					t.Fatalf("call %d: Submit(%s, %s) succeeded again for an already-applied (student,job) pair", i, studentAccount, jobID)
				}
				var appErr *apperror.AppError
				if !errors.As(err, &appErr) || appErr.Code != apperror.CodeConflict {
					t.Fatalf("call %d: expected CodeConflict for duplicate (student,job) pair, got: %v", i, err)
				}
			} else {
				if err != nil {
					t.Fatalf("call %d: first Submit(%s, %s) for a fresh (student,job) pair must succeed, got: %v", i, studentAccount, jobID, err)
				}
				seenSuccess[p] = true
			}
		}

		// Cross-check: the persisted set must contain at most one
		// application per (student, job) pair, and exactly one per pair
		// that ever succeeded.
		seenInRepo := map[pair]int{}
		for _, app := range applications.byID {
			student, err := students.FindByID(ctx, app.StudentID)
			if err != nil {
				t.Fatalf("persisted application references an unknown student: %v", err)
			}
			seenInRepo[pair{student.AccountID, app.JobID}]++
		}
		for p, count := range seenInRepo {
			if count != 1 {
				t.Fatalf("(student=%s, job=%s) has %d persisted applications, want exactly 1", p.studentAccount, p.jobID, count)
			}
		}
		if len(seenInRepo) != len(seenSuccess) {
			t.Fatalf("persisted distinct pairs (%d) does not match successfully-submitted pairs (%d)", len(seenInRepo), len(seenSuccess))
		}
	})
}

// TestProperty_StatusOnlyMovesAlongCanTransition asserts that, end to end
// through the service (not just domain.CanTransition in isolation), every
// status reachable via UpdateStatusByCompany / Withdraw is one that
// domain.CanTransition allows from the application's prior status —
// i.e. the service never persists a transition CanTransition rejects.
func TestProperty_StatusOnlyMovesAlongCanTransition(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		f := newFixture()
		ctx := context.Background()

		app, err := f.svc.Submit(ctx, f.student.AccountID, f.job.ID)
		if err != nil {
			t.Fatalf("setup: Submit must succeed: %v", err)
		}

		steps := generators.ValidTransitionSequence(t)
		current := appdomain.StatusApplied
		for i, step := range steps {
			var updated appdomain.Application
			var transitionErr error
			switch step.Actor {
			case appdomain.ActorCompany:
				updated, transitionErr = f.svc.UpdateStatusByCompany(ctx, f.company.AccountID, app.ID, step.To)
			case appdomain.ActorStudent:
				updated, transitionErr = f.svc.Withdraw(ctx, f.student.AccountID, app.ID)
			}

			if transitionErr != nil {
				t.Fatalf("step %d: expected transition %q -> %q by %q to succeed (generator only produces CanTransition-valid steps): %v",
					i, current, step.To, step.Actor, transitionErr)
			}
			if !appdomain.CanTransition(current, updated.Status, step.Actor) {
				t.Fatalf("step %d: service persisted transition %q -> %q which domain.CanTransition rejects", i, current, updated.Status)
			}
			current = updated.Status
		}
	})
}
