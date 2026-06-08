// Package generators provides reusable, domain-constrained `rapid`
// generators shared across property-based tests (PBT-07: generator
// quality — custom generators for domain types, not raw primitives).
package generators

import (
	"fmt"
	"strings"

	"pgregory.net/rapid"

	appdomain "backend/internal/application/domain"
	companydomain "backend/internal/companyjob/domain"
	studentdomain "backend/internal/studentprofile/domain"
)

// Email generates syntactically valid, realistic-looking email addresses —
// not arbitrary strings — so Auth-related properties exercise the actual
// domain constraint ("valid email format").
func Email(t *rapid.T) string {
	local := rapid.StringMatching(`[a-z][a-z0-9]{2,9}`).Draw(t, "local")
	domainName := rapid.StringMatching(`[a-z][a-z0-9]{2,9}`).Draw(t, "domain")
	tld := rapid.SampledFrom([]string{"com", "jp", "ac.jp", "org"}).Draw(t, "tld")
	return fmt.Sprintf("%s@%s.%s", local, domainName, tld)
}

// Password generates realistic passwords within typical length bounds —
// constrained, not unbounded strings (PBT-07: constrained primitives).
func Password(t *rapid.T) string {
	return rapid.StringN(8, 64, -1).Draw(t, "password")
}

// AccountType generates one of the known account types.
func AccountType(t *rapid.T) studentdomain.BasicInfo {
	return studentdomain.BasicInfo{
		Name:       rapid.StringMatching(`[A-Za-z ]{2,20}`).Draw(t, "name"),
		University: rapid.StringMatching(`[A-Za-z ]{2,30}`).Draw(t, "university"),
		Year:       rapid.SampledFrom([]string{"B1", "B2", "B3", "B4", "M1", "M2"}).Draw(t, "year"),
	}
}

var sampleSkills = []string{"Go", "Python", "JavaScript", "SQL", "Design", "Marketing", "Sales", "Research"}
var sampleIndustries = []string{"IT", "Finance", "Manufacturing", "Retail", "Healthcare", "Education"}
var sampleJobTypes = []string{"Engineering", "Sales", "Marketing", "Design", "Research", "Operations"}
var sampleLocations = []string{"Tokyo", "Osaka", "Nagoya", "Fukuoka", "Sapporo", "Remote"}

// Skills generates a small, realistic set of skills drawn from a known
// vocabulary, avoiding meaningless random strings (PBT-07).
func Skills(t *rapid.T) []string {
	return rapid.SliceOfDistinct(rapid.SampledFrom(sampleSkills), func(s string) string { return s }).
		Filter(func(s []string) bool { return len(s) <= 5 }).
		Draw(t, "skills")
}

// DesiredConditions generates desired job conditions drawn from the same
// realistic vocabulary used for job postings, so attribute-matching
// properties are exercised meaningfully.
func DesiredConditions(t *rapid.T) studentdomain.DesiredConditions {
	return studentdomain.DesiredConditions{
		Industry: rapid.SampledFrom(sampleIndustries).Draw(t, "desired_industry"),
		JobType:  rapid.SampledFrom(sampleJobTypes).Draw(t, "desired_job_type"),
		Location: rapid.SampledFrom(sampleLocations).Draw(t, "desired_location"),
	}
}

// StudentProfile generates a structurally valid student profile with
// realistic, bounded field values.
func StudentProfile(t *rapid.T) studentdomain.StudentProfile {
	return studentdomain.StudentProfile{
		ID:                rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Draw(t, "profile_id"),
		AccountID:         rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Draw(t, "account_id"),
		BasicInfo:         AccountType(t),
		SelfIntroduction:  rapid.StringN(0, 200, -1).Draw(t, "self_introduction"),
		Skills:            Skills(t),
		DesiredConditions: DesiredConditions(t),
	}
}

// JobConditions generates structurally valid job conditions.
func JobConditions(t *rapid.T) companydomain.JobConditions {
	return companydomain.JobConditions{
		Salary:         rapid.StringMatching(`[0-9]{3},[0-9]{3} ?- ?[0-9]{3},[0-9]{3} JPY/month`).Draw(t, "salary"),
		WorkingHours:   rapid.SampledFrom([]string{"9:00-18:00", "10:00-19:00", "Flexible"}).Draw(t, "working_hours"),
		RequiredSkills: Skills(t),
	}
}

// JobPosting generates a structurally valid, realistic job posting. The
// status is drawn from the full valid range — including "closed" — so
// tests of the "search/recommendation only return open postings"
// invariant have closed postings to filter out (PBT-07: edge cases).
func JobPosting(t *rapid.T) companydomain.JobPosting {
	return companydomain.JobPosting{
		ID:          rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Draw(t, "job_id"),
		CompanyID:   rapid.StringMatching(`[a-f0-9]{8}-[a-f0-9]{4}`).Draw(t, "company_id"),
		JobType:     rapid.SampledFrom(sampleJobTypes).Draw(t, "job_type"),
		Description: rapid.StringN(0, 300, -1).Draw(t, "description"),
		Conditions:  JobConditions(t),
		Location:    rapid.SampledFrom(sampleLocations).Draw(t, "location"),
		Status:      rapid.SampledFrom([]companydomain.JobStatus{companydomain.JobStatusOpen, companydomain.JobStatusClosed}).Draw(t, "status"),
	}
}

// OpenJobPosting generates a job posting guaranteed to be open.
func OpenJobPosting(t *rapid.T) companydomain.JobPosting {
	job := JobPosting(t)
	job.Status = companydomain.JobStatusOpen
	return job
}

// ApplicationStatus generates one of the five known application statuses.
func ApplicationStatus(t *rapid.T) appdomain.Status {
	return rapid.SampledFrom([]appdomain.Status{
		appdomain.StatusApplied,
		appdomain.StatusInReview,
		appdomain.StatusOffered,
		appdomain.StatusRejected,
		appdomain.StatusWithdrawn,
	}).Draw(t, "application_status")
}

// ValidTransitionSequence generates a sequence of (status, actor) pairs
// that forms a valid walk through the application status lifecycle,
// starting from "applied" — used to assert that every step along a valid
// path is accepted by domain.CanTransition (an "induction"-style property:
// a property proven for each step extends to the whole walk).
type TransitionStep struct {
	To    appdomain.Status
	Actor appdomain.Actor
}

func ValidTransitionSequence(t *rapid.T) []TransitionStep {
	var steps []TransitionStep
	current := appdomain.StatusApplied

	length := rapid.IntRange(0, 4).Draw(t, "sequence_length")
	for i := 0; i < length; i++ {
		options := nextOptions(current)
		if len(options) == 0 {
			break
		}
		choice := rapid.SampledFrom(options).Draw(t, fmt.Sprintf("step_%d", i))
		steps = append(steps, choice)
		current = choice.To
	}
	return steps
}

func nextOptions(from appdomain.Status) []TransitionStep {
	switch from {
	case appdomain.StatusApplied:
		return []TransitionStep{
			{To: appdomain.StatusInReview, Actor: appdomain.ActorCompany},
			{To: appdomain.StatusWithdrawn, Actor: appdomain.ActorStudent},
		}
	case appdomain.StatusInReview:
		return []TransitionStep{
			{To: appdomain.StatusOffered, Actor: appdomain.ActorCompany},
			{To: appdomain.StatusRejected, Actor: appdomain.ActorCompany},
			{To: appdomain.StatusWithdrawn, Actor: appdomain.ActorStudent},
		}
	default:
		return nil
	}
}

// SearchKeyword generates a short, realistic search keyword.
func SearchKeyword(t *rapid.T) string {
	return strings.ToLower(rapid.SampledFrom(sampleJobTypes).Draw(t, "keyword"))
}
