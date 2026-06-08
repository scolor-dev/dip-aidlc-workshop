package domain

import "time"

// JobStatus is the publication state of a job posting.
type JobStatus string

const (
	JobStatusOpen   JobStatus = "open"
	JobStatusClosed JobStatus = "closed"
)

// Valid reports whether the JobStatus is one of the known values.
func (s JobStatus) Valid() bool {
	return s == JobStatusOpen || s == JobStatusClosed
}

// JobConditions holds salary, working hours and required-skill information.
type JobConditions struct {
	Salary          string   `json:"salary"`
	WorkingHours    string   `json:"working_hours"`
	RequiredSkills  []string `json:"required_skills"`
}

// JobPosting is a job listing owned by a company (US-C3, US-C4), searchable
// by students (US-S3, US-S5) and scored by Recommendation (US-S4).
type JobPosting struct {
	ID          string
	CompanyID   string
	JobType     string
	Description string
	Conditions  JobConditions
	Location    string
	Status      JobStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IsOpen reports whether the posting is currently visible to students in
// Search and Recommendation results (business-rules.md §6).
func (j JobPosting) IsOpen() bool {
	return j.Status == JobStatusOpen
}
