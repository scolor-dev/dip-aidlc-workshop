// Package domain defines the CompanyProfile and JobPosting entities
// (US-C2, US-C3, US-C4, US-S3, US-S5).
// See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §3-4
package domain

import "time"

// CompanyProfile describes a company's business, culture and size.
type CompanyProfile struct {
	ID                  string
	AccountID           string
	CompanyName         string
	BusinessDescription string
	Culture             string
	Size                string
	UpdatedAt           time.Time
}
