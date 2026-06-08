package service_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/notification"
	"backend/internal/notification/domain"
	"backend/internal/notification/service"
)

// fakeRepository is an in-memory stand-in for the pgx-backed Repository.
type fakeRepository struct {
	mu     sync.Mutex
	byID   map[string]domain.Notification
	nextID int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{byID: map[string]domain.Notification{}}
}

func (f *fakeRepository) Create(_ context.Context, n domain.Notification) (domain.Notification, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nextID++
	n.ID = "notification-" + itoa(f.nextID)
	f.byID[n.ID] = n
	return n, nil
}

func (f *fakeRepository) ListByTargetUserID(_ context.Context, targetUserID string) ([]domain.Notification, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var result []domain.Notification
	for _, n := range f.byID {
		if n.TargetUserID == targetUserID {
			result = append(result, n)
		}
	}
	return result, nil
}

func (f *fakeRepository) MarkAsRead(_ context.Context, id, targetUserID string) (domain.Notification, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n, ok := f.byID[id]
	if !ok || n.TargetUserID != targetUserID {
		return domain.Notification{}, errors.New("notification not found")
	}
	n.IsRead = true
	f.byID[id] = n
	return n, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// --- Example-based tests (PBT-10) ---

func TestPublish_PersistsNotificationForResolvedRecipient(t *testing.T) {
	repo := newFakeRepository()
	svc := service.NewNotificationService(repo, silentLogger())

	svc.Publish(context.Background(), notification.Event{
		Type: notification.EventNewApplicationReceived,
		TargetAccountResolver: func(context.Context) (string, error) {
			return "account-company-1", nil
		},
		Context: map[string]any{"application_id": "application-1"},
	})

	list, err := svc.List(context.Background(), "account-company-1")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, notification.EventNewApplicationReceived, list[0].EventType)
	assert.False(t, list[0].IsRead)
}

func TestPublish_BestEffort_ResolverFailureDoesNotPanic(t *testing.T) {
	repo := newFakeRepository()
	svc := service.NewNotificationService(repo, silentLogger())

	assert.NotPanics(t, func() {
		svc.Publish(context.Background(), notification.Event{
			Type: notification.EventApplicationStatusChanged,
			TargetAccountResolver: func(context.Context) (string, error) {
				return "", errors.New("could not resolve recipient")
			},
		})
	})

	list, err := svc.List(context.Background(), "account-company-1")
	require.NoError(t, err)
	assert.Empty(t, list, "a failed resolution must not persist a notification")
}

func TestMarkAsRead_ScopedToOwnNotifications(t *testing.T) {
	repo := newFakeRepository()
	svc := service.NewNotificationService(repo, silentLogger())
	ctx := context.Background()

	svc.Publish(ctx, notification.Event{
		Type:                  notification.EventNewApplicationReceived,
		TargetAccountResolver: func(context.Context) (string, error) { return "account-owner", nil },
	})
	list, err := svc.List(ctx, "account-owner")
	require.NoError(t, err)
	require.Len(t, list, 1)

	_, err = svc.MarkAsRead(ctx, "account-someone-else", list[0].ID)
	require.Error(t, err, "marking another account's notification as read must fail")

	updated, err := svc.MarkAsRead(ctx, "account-owner", list[0].ID)
	require.NoError(t, err)
	assert.True(t, updated.IsRead)
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_ReadStateOnlyMovesUnreadToRead asserts the notification
// read-state invariant documented at NotificationService.MarkAsRead: the
// IsRead flag only ever transitions false -> true, and MarkAsRead is
// idempotent — calling it again on an already-read notification leaves it
// read (never reverts to unread, never errors).
func TestProperty_ReadStateOnlyMovesUnreadToRead(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := newFakeRepository()
		svc := service.NewNotificationService(repo, silentLogger())
		ctx := context.Background()
		targetUser := "account-under-test"

		svc.Publish(ctx, notification.Event{
			Type:                  notification.EventNewApplicationReceived,
			TargetAccountResolver: func(context.Context) (string, error) { return targetUser, nil },
		})
		list, err := svc.List(ctx, targetUser)
		if err != nil || len(list) != 1 {
			t.Fatalf("setup: expected exactly one notification, got %d (err=%v)", len(list), err)
		}
		notificationID := list[0].ID
		if list[0].IsRead {
			t.Fatalf("a freshly published notification must start unread")
		}

		markCount := rapid.IntRange(1, 4).Draw(t, "mark_count")
		for i := 0; i < markCount; i++ {
			updated, err := svc.MarkAsRead(ctx, targetUser, notificationID)
			if err != nil {
				t.Fatalf("MarkAsRead call #%d must succeed (idempotent): %v", i+1, err)
			}
			if !updated.IsRead {
				t.Fatalf("MarkAsRead call #%d: IsRead must be true, the read-state invariant forbids reverting to unread", i+1)
			}
		}

		final, err := svc.List(ctx, targetUser)
		if err != nil || len(final) != 1 || !final[0].IsRead {
			t.Fatalf("final state must be exactly one read notification, got %+v (err=%v)", final, err)
		}
	})
}
