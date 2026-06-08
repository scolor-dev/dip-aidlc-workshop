// Package domain defines the Notification entity (US-S8, and the
// US-S6/US-C7 event triggers described in business-rules.md §5).
// See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §6
package domain

import "time"

// EventType identifies the kind of event a notification represents.
// It is an extensible enum: new event types can be added without changing
// the Publisher interface signature (business-rules.md §5).
type EventType string

const (
	EventNewApplicationReceived  EventType = "new_application_received"
	EventApplicationStatusChanged EventType = "application_status_changed"
)

// Notification is an event-driven message addressed to an account.
type Notification struct {
	ID           string
	TargetUserID string
	EventType    EventType
	Context      map[string]any
	IsRead       bool
	CreatedAt    time.Time
}
