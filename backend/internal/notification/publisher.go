// Package notification defines the cross-module Publish contract used by
// other services (e.g. Application) to emit notification events without
// depending on the Notification module's storage details — the decoupled
// "Notification.Publish interface" referenced by the hybrid orchestration
// approach in application-design.md.
package notification

import (
	"context"

	"backend/internal/notification/domain"
)

// EventType identifies the kind of event being published. It is an alias
// for the domain type so callers can use either package interchangeably.
type EventType = domain.EventType

// Re-exported event type constants (business-rules.md §5).
const (
	EventNewApplicationReceived   = domain.EventNewApplicationReceived
	EventApplicationStatusChanged = domain.EventApplicationStatusChanged
)

// Event describes a notification to publish. TargetAccountResolver defers
// the (possibly failable) lookup of the recipient's account ID to publish
// time, so publishing modules don't need to pre-resolve it themselves and
// the notification package doesn't need to know how to resolve it.
type Event struct {
	Type                  EventType
	TargetAccountResolver func(ctx context.Context) (string, error)
	Context               map[string]any
}

// Publisher is implemented by the Notification service and consumed by any
// module that needs to emit notification events, keeping those modules
// decoupled from Notification's storage and delivery details.
type Publisher interface {
	Publish(ctx context.Context, event Event)
}
