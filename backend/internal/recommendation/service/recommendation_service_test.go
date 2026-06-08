package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	companydomain "backend/internal/companyjob/domain"
	"backend/internal/platform/apperror"
	"backend/internal/recommendation/service"
	studentdomain "backend/internal/studentprofile/domain"
	"backend/internal/testutil/generators"
)

// fakeProfileRepository is a minimal stand-in for Recommendation's narrow
// ProfileRepository (FindByAccountID only).
type fakeProfileRepository struct {
	byAccount map[string]studentdomain.StudentProfile
}

func (f *fakeProfileRepository) FindByAccountID(_ context.Context, accountID string) (studentdomain.StudentProfile, error) {
	profile, ok := f.byAccount[accountID]
	if !ok {
		return studentdomain.StudentProfile{}, service.ErrNotFound
	}
	return profile, nil
}

// fakeJobRepository is a minimal stand-in for Recommendation's narrow
// JobRepository (ListOpen only).
type fakeJobRepository struct {
	postings []companydomain.JobPosting
}

func (f *fakeJobRepository) ListOpen(_ context.Context) ([]companydomain.JobPosting, error) {
	return f.postings, nil
}

// --- Example-based tests (PBT-10) ---

func TestGetRecommendedJobs_RequiresCompleteProfile(t *testing.T) {
	svc := service.NewRecommendationService(
		&fakeProfileRepository{byAccount: map[string]studentdomain.StudentProfile{}},
		&fakeJobRepository{},
	)

	_, err := svc.GetRecommendedJobs(context.Background(), "account-without-profile")

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeValidation, appErr.Code)
}

func TestGetRecommendedJobs_RanksHighestScoreFirst(t *testing.T) {
	profile := studentdomain.StudentProfile{
		AccountID: "account-1",
		DesiredConditions: studentdomain.DesiredConditions{
			JobType:  "Engineering",
			Location: "Tokyo",
			Industry: "IT",
		},
		Skills:           []string{"Go"},
		SelfIntroduction: "I love building backend systems in Go",
	}
	strongMatch := companydomain.JobPosting{
		ID: "job-strong", JobType: "Engineering", Location: "Tokyo",
		Description: "IT internship building backend systems",
		Conditions:  companydomain.JobConditions{RequiredSkills: []string{"Go"}},
		Status:      companydomain.JobStatusOpen,
	}
	weakMatch := companydomain.JobPosting{
		ID: "job-weak", JobType: "Sales", Location: "Osaka",
		Description: "Retail sales associate role",
		Status:      companydomain.JobStatusOpen,
	}

	svc := service.NewRecommendationService(
		&fakeProfileRepository{byAccount: map[string]studentdomain.StudentProfile{"account-1": profile}},
		&fakeJobRepository{postings: []companydomain.JobPosting{weakMatch, strongMatch}},
	)

	scored, err := svc.GetRecommendedJobs(context.Background(), "account-1")

	require.NoError(t, err)
	require.Len(t, scored, 2)
	assert.Equal(t, "job-strong", scored[0].Job.ID, "the posting matching more attributes/skills must rank first")
	assert.Greater(t, scored[0].Score, scored[1].Score)
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_RecommendationScoreStaysWithinDocumentedRange asserts the
// invariant documented at recommendation_service.go's attributeScore /
// textSkillScore: every computed score is bounded to [0, 5]
// (attributeScore in [0,3] + textSkillScore in [0,2]), for arbitrary
// profile/posting combinations — including edge cases like empty skills,
// empty self-introductions, and postings with no description.
func TestProperty_RecommendationScoreStaysWithinDocumentedRange(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		profile := generators.StudentProfile(t)
		profile.AccountID = "account-under-test"

		postingCount := rapid.IntRange(0, 8).Draw(t, "posting_count")
		postings := make([]companydomain.JobPosting, 0, postingCount)
		for i := 0; i < postingCount; i++ {
			postings = append(postings, generators.OpenJobPosting(t))
		}

		svc := service.NewRecommendationService(
			&fakeProfileRepository{byAccount: map[string]studentdomain.StudentProfile{profile.AccountID: profile}},
			&fakeJobRepository{postings: postings},
		)

		scored, err := svc.GetRecommendedJobs(context.Background(), profile.AccountID)
		if err != nil {
			t.Fatalf("GetRecommendedJobs must not fail for a complete profile: %v", err)
		}

		for _, s := range scored {
			if s.Score < 0 || s.Score > 5 {
				t.Fatalf("score %v for posting %q is outside the documented [0,5] range", s.Score, s.Job.ID)
			}
		}

		for i := 1; i < len(scored); i++ {
			if scored[i-1].Score < scored[i].Score {
				t.Fatalf("results are not sorted highest-score-first: position %d (%v) < position %d (%v)",
					i-1, scored[i-1].Score, i, scored[i].Score)
			}
		}
	})
}
