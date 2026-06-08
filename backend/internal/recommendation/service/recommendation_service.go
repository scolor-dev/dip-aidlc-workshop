// Package service implements the Recommendation module's business logic:
// scoring and ranking open job postings for a student (US-S4), per
// business-rules.md §4 and business-logic-model.md §Recommendation.
package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	companydomain "backend/internal/companyjob/domain"
	"backend/internal/platform/apperror"
	studentdomain "backend/internal/studentprofile/domain"
)

// ErrNotFound is returned by the profile repository when no profile exists.
var ErrNotFound = errors.New("student profile not found")

// ProfileRepository is the read-side dependency on StudentProfile, scoped
// to what Recommendation needs (avoids depending on the whole service).
type ProfileRepository interface {
	FindByAccountID(ctx context.Context, accountID string) (studentdomain.StudentProfile, error)
}

// JobRepository provides the pool of open job postings to score.
type JobRepository interface {
	ListOpen(ctx context.Context) ([]companydomain.JobPosting, error)
}

// ScoredJob pairs a job posting with its computed recommendation score.
type ScoredJob struct {
	Job   companydomain.JobPosting
	Score float64
}

// RecommendationService scores open job postings against a student's
// desired conditions, self-introduction and skills (business-rules.md §4),
// and returns them ranked highest-score-first.
//
// The scoring is deliberately split into independent components
// (attribute matching, text/skill matching) so each can be tuned or
// extended without changing the overall ranking flow.
type RecommendationService struct {
	profiles ProfileRepository
	jobs     JobRepository
}

// NewRecommendationService builds a RecommendationService.
func NewRecommendationService(profiles ProfileRepository, jobs JobRepository) *RecommendationService {
	return &RecommendationService{profiles: profiles, jobs: jobs}
}

// GetRecommendedJobs returns open job postings ranked by recommendation
// score, requiring the student to have a complete profile first
// (business-rules.md §1 — shared precondition with Application).
func (s *RecommendationService) GetRecommendedJobs(ctx context.Context, studentAccountID string) ([]ScoredJob, error) {
	profile, err := s.profiles.FindByAccountID(ctx, studentAccountID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.New(apperror.CodeValidation, "complete your student profile before viewing recommendations")
		}
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to load student profile", err)
	}

	postings, err := s.jobs.ListOpen(ctx)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to load job postings", err)
	}

	scored := make([]ScoredJob, 0, len(postings))
	for _, job := range postings {
		scored = append(scored, ScoredJob{
			Job:   job,
			Score: attributeScore(profile, job) + textSkillScore(profile, job),
		})
	}

	sort.SliceStable(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return scored, nil
}

// attributeScore rewards matches between the student's desired conditions
// and the posting's attributes (industry/job type/location).
//
// It always returns a value in [0, 3] — one point per matching attribute —
// which keeps the overall score within a documented, testable range
// (PBT-03 invariant: "recommendation score stays within range").
func attributeScore(profile studentdomain.StudentProfile, job companydomain.JobPosting) float64 {
	var score float64
	cond := profile.DesiredConditions

	if matches(cond.JobType, job.JobType) {
		score++
	}
	if matches(cond.Location, job.Location) {
		score++
	}
	if containsAny(job.Description, splitTerms(cond.Industry)) {
		score++
	}

	return score
}

// textSkillScore rewards overlap between the student's self-introduction /
// skills and the posting's description and required skills.
//
// It always returns a value in [0, 2], keeping the contribution bounded
// regardless of text length (PBT-03 invariant: score stays within range).
func textSkillScore(profile studentdomain.StudentProfile, job companydomain.JobPosting) float64 {
	jobText := strings.ToLower(job.Description + " " + strings.Join(job.Conditions.RequiredSkills, " "))

	var score float64
	if containsAny(jobText, normalizeTerms(profile.Skills)) {
		score++
	}
	if containsAny(jobText, splitTerms(profile.SelfIntroduction)) {
		score++
	}

	return score
}

func matches(desired, actual string) bool {
	desired = strings.TrimSpace(strings.ToLower(desired))
	actual = strings.TrimSpace(strings.ToLower(actual))
	return desired != "" && actual != "" && desired == actual
}

func splitTerms(text string) []string {
	return normalizeTerms(strings.Fields(text))
}

func normalizeTerms(terms []string) []string {
	normalized := make([]string, 0, len(terms))
	for _, t := range terms {
		t = strings.TrimSpace(strings.ToLower(t))
		if t != "" {
			normalized = append(normalized, t)
		}
	}
	return normalized
}

func containsAny(haystack string, needles []string) bool {
	haystack = strings.ToLower(haystack)
	for _, n := range needles {
		if n != "" && strings.Contains(haystack, n) {
			return true
		}
	}
	return false
}
