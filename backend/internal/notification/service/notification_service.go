// Package service implements the Notification module's business logic:
// publishing event-driven notifications and letting users view/mark them
// as read (US-S8), per business-rules.md §5-6 and
// business-logic-model.md §Notification.
package service

import (
	"context"
	"log/slog"

	"backend/internal/notification"
	"backend/internal/notification/domain"
	"backend/internal/platform/apperror"
)

// Repository persists and retrieves Notification records.
type Repository interface {
	Create(ctx context.Context, n domain.Notification) (domain.Notification, error)
	ListByTargetUserID(ctx context.Context, targetUserID string) ([]domain.Notification, error)
	MarkAsRead(ctx context.Context, id, targetUserID string) (domain.Notification, error)
}

// NotificationService implements notification.Publisher and the
// user-facing notification list / mark-as-read operations.
type NotificationService struct {
	repo   Repository
	logger *slog.Logger
}

// NewNotificationService builds a NotificationService.
func NewNotificationService(repo Repository, logger *slog.Logger) *NotificationService {
	return &NotificationService{repo: repo, logger: logger}
}

// compile-time assertion that NotificationService satisfies the
// cross-module Publisher contract consumed by Application etc.
var _ notification.Publisher = (*NotificationService)(nil)

// Publish resolves the recipient and persists the notification.
//
// Notification delivery is intentionally best-effort and side-channel to
// the triggering business operation (e.g. submitting an application must
// succeed even if notifying the company fails) — failures are logged via
// the structured logger rather than propagated, consistent with treating
// Notification.Publish as a decoupled, fire-and-forget interface
// (application-design.md hybrid orchestration).
func (s *NotificationService) Publish(ctx context.Context, event notification.Event) {
	targetUserID, err := event.TargetAccountResolver(ctx)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to resolve notification recipient",
			"event_type", event.Type, "error", err)
		return
	}

	if _, err := s.repo.Create(ctx, domain.Notification{
		TargetUserID: targetUserID,
		EventType:    event.Type,
		Context:      event.Context,
	}); err != nil {
		s.logger.ErrorContext(ctx, "failed to persist notification",
			"event_type", event.Type, "target_user_id", targetUserID, "error", err)
	}
}

// List returns all notifications addressed to the given account (US-S8),
// including their read/unread state.
func (s *NotificationService) List(ctx context.Context, targetUserID string) ([]domain.Notification, error) {
	notifications, err := s.repo.ListByTargetUserID(ctx, targetUserID)
	if err != nil {
		return nil, apperror.Wrap(apperror.CodeInternal, "failed to list notifications", err)
	}
	return notifications, nil
}

// MarkAsRead marks a single notification as read (business-rules.md §6),
// scoped to the requesting user's own notifications. The read flag only
// ever moves unread -> read — the notification read-state invariant
// verified by property-based tests (PBT-03) — never back to unread.
func (s *NotificationService) MarkAsRead(ctx context.Context, targetUserID, notificationID string) (domain.Notification, error) {
	updated, err := s.repo.MarkAsRead(ctx, notificationID, targetUserID)
	if err != nil {
		return domain.Notification{}, apperror.New(apperror.CodeNotFound, "notification not found")
	}
	return updated, nil
}
