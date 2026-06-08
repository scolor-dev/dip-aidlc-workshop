// Package domain defines the StudentProfile entity (US-S2).
// See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §2
package domain

import "time"

// BasicInfo holds the student's name, university and year of study.
type BasicInfo struct {
	Name       string `json:"name"`
	University string `json:"university"`
	Year       string `json:"year"`
}

// DesiredConditions holds the student's desired job conditions, used by
// both Search filtering and Recommendation matching.
type DesiredConditions struct {
	Industry string `json:"industry"`
	JobType  string `json:"job_type"`
	Location string `json:"location"`
}

// StudentProfile is a student's self-introduction, skills and desired
// conditions, referenced by Application and Recommendation.
type StudentProfile struct {
	ID                string
	AccountID         string
	BasicInfo         BasicInfo
	SelfIntroduction  string
	Skills            []string
	DesiredConditions DesiredConditions
	UpdatedAt         time.Time
}
