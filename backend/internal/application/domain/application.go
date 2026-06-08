// Package domain defines the Application and StatusChangeRecord entities
// (US-S6, US-S7, US-C5, US-C6, US-C7).
// See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §5
// and business-rules.md §3 (status lifecycle).
package domain

import "time"

// Status is a selection-process status for an application.
type Status string

const (
	StatusApplied   Status = "applied"
	StatusInReview  Status = "in_review"
	StatusOffered   Status = "offered"
	StatusRejected  Status = "rejected"
	StatusWithdrawn Status = "withdrawn"
)

// Valid reports whether the Status is one of the known values.
func (s Status) Valid() bool {
	switch s {
	case StatusApplied, StatusInReview, StatusOffered, StatusRejected, StatusWithdrawn:
		return true
	}
	return false
}

// IsFinal reports whether the status is a terminal state from which no
// further transitions are allowed (business-rules.md §3: "最終状態").
func (s Status) IsFinal() bool {
	return s == StatusOffered || s == StatusRejected || s == StatusWithdrawn
}

// Actor identifies who initiated a status change.
type Actor string

const (
	ActorCompany Actor = "company"
	ActorStudent Actor = "student"
)

// StatusChangeRecord captures a single transition in an application's
// status history, including who made the change and when.
type StatusChangeRecord struct {
	FromStatus Status
	ToStatus   Status
	ChangedAt  time.Time
	ChangedBy  Actor
}

// Application represents a student's application to a job posting. The
// pair (StudentID, JobID) is unique — enforced both at the database level
// (uq_applications_student_job) and as a PBT-tested invariant.
type Application struct {
	ID            string
	StudentID     string
	JobID         string
	Status        Status
	StatusHistory []StatusChangeRecord
	AppliedAt     time.Time
}

// allowedTransitions encodes the status lifecycle from business-rules.md §3:
//
//	[Applied] --company--> [InReview] --company--> [Offered]
//	    |                       |
//	    |                       +--company--> [Rejected]
//	    |
//	    +--student (any time before a final state)--> [Withdrawn]
var allowedTransitions = map[Status]map[Status]Actor{
	StatusApplied: {
		StatusInReview:  ActorCompany,
		StatusWithdrawn: ActorStudent,
	},
	StatusInReview: {
		StatusOffered:   ActorCompany,
		StatusRejected:  ActorCompany,
		StatusWithdrawn: ActorStudent,
	},
}

// CanTransition reports whether moving from `from` to `to` by the given
// actor is allowed by the status lifecycle. This is the single source of
// truth for the "status transitions only follow the documented lifecycle"
// invariant (PBT-03), used both to validate requested transitions and to
// generate only-valid sequences in property-based tests.
func CanTransition(from, to Status, actor Actor) bool {
	allowed, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	requiredActor, ok := allowed[to]
	return ok && requiredActor == actor
}
