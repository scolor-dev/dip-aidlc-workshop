// Package repository provides the pgx-backed implementation of
// Notification's Repository (migration 0006_create_notifications.sql).
package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend/internal/notification/domain"
)

// Repository persists Notification records in PostgreSQL via pgx,
// satisfying notification/service.Repository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository builds a Repository backed by the given pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// ErrNotFound is returned when a notification cannot be found for the
// given (id, target user) pair — including when it exists but belongs to
// someone else, which NotificationService.MarkAsRead must reject identically
// (no information leak about other users' notifications).
var ErrNotFound = errors.New("notification not found")

// Create persists a new notification (always starting unread).
func (r *Repository) Create(ctx context.Context, n domain.Notification) (domain.Notification, error) {
	contextJSON, err := json.Marshal(n.Context)
	if err != nil {
		return domain.Notification{}, err
	}

	const query = `
		INSERT INTO notifications (target_user_id, event_type, context)
		VALUES ($1, $2, $3)
		RETURNING id, target_user_id, event_type, context, is_read, created_at`

	return r.scanOne(ctx, query, n.TargetUserID, string(n.EventType), contextJSON)
}

// ListByTargetUserID returns every notification addressed to an account
// (US-S8), newest first, including read/unread state.
func (r *Repository) ListByTargetUserID(ctx context.Context, targetUserID string) ([]domain.Notification, error) {
	const query = `
		SELECT id, target_user_id, event_type, context, is_read, created_at
		FROM notifications
		WHERE target_user_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, targetUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notifications := make([]domain.Notification, 0)
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}

// MarkAsRead flips is_read to true for a notification owned by the given
// user (business-rules.md §6 and the read-state invariant: unread -> read
// only). Scoping the WHERE clause to target_user_id makes "not mine" and
// "doesn't exist" indistinguishable, matching NotificationService's
// authorization semantics.
func (r *Repository) MarkAsRead(ctx context.Context, id, targetUserID string) (domain.Notification, error) {
	const query = `
		UPDATE notifications SET is_read = true
		WHERE id = $1 AND target_user_id = $2
		RETURNING id, target_user_id, event_type, context, is_read, created_at`

	return r.scanOne(ctx, query, id, targetUserID)
}

func (r *Repository) scanOne(ctx context.Context, query string, args ...any) (domain.Notification, error) {
	row := r.pool.QueryRow(ctx, query, args...)
	n, err := scanNotification(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Notification{}, ErrNotFound
		}
		return domain.Notification{}, err
	}
	return n, nil
}

// rowScanner abstracts over pgx.Row and pgx.Rows so a single scan routine
// serves both single-row and multi-row queries.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotification(row rowScanner) (domain.Notification, error) {
	var (
		n           domain.Notification
		eventType   string
		contextJSON []byte
	)

	if err := row.Scan(&n.ID, &n.TargetUserID, &eventType, &contextJSON, &n.IsRead, &n.CreatedAt); err != nil {
		return domain.Notification{}, err
	}

	n.EventType = domain.EventType(eventType)
	if len(contextJSON) > 0 {
		if err := json.Unmarshal(contextJSON, &n.Context); err != nil {
			return domain.Notification{}, err
		}
	}
	return n, nil
}
