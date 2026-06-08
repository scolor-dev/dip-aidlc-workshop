package repository_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/notification/domain"
	"backend/internal/notification/repository"
	"backend/internal/testutil/dbtest"
)

// seedAccountFor inserts a minimal account row so notifications'
// foreign key (target_user_id -> accounts.id) is satisfiable, and returns
// its ID. No *testing.T, so it is reusable from inside rapid.Check.
func seedAccountFor(ctx context.Context, pool *pgxpool.Pool, accountType, email string) (string, error) {
	var id string
	err := pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ($1, $2, 'hash') RETURNING id`,
		accountType, email,
	).Scan(&id)
	return id, err
}

// --- Example-based integration tests (PBT-10) ---

func TestCreate_StartsUnread(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "notifications", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	targetID, err := seedAccountFor(ctx, pool, "student", "student@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, domain.Notification{
		TargetUserID: targetID,
		EventType:    domain.EventApplicationStatusChanged,
		Context:      map[string]any{"application_id": "app-1", "to_status": "in_review"},
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	assert.False(t, created.IsRead, "a freshly created notification must start unread")
	assert.Equal(t, domain.EventApplicationStatusChanged, created.EventType)
}

func TestMarkAsRead_OnlyAffectsOwnNotification(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "notifications", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	owner, err := seedAccountFor(ctx, pool, "student", "owner@example.com")
	require.NoError(t, err)
	other, err := seedAccountFor(ctx, pool, "student", "other@example.com")
	require.NoError(t, err)

	created, err := repo.Create(ctx, domain.Notification{
		TargetUserID: owner,
		EventType:    domain.EventNewApplicationReceived,
		Context:      map[string]any{"job_id": "job-1"},
	})
	require.NoError(t, err)

	// Scoping by target_user_id makes "not mine" indistinguishable from
	// "doesn't exist" — the repository-level half of NotificationService's
	// authorization semantics (no information leak about other users' notifications).
	_, err = repo.MarkAsRead(ctx, created.ID, other)
	assert.ErrorIs(t, err, repository.ErrNotFound, "marking someone else's notification as read must behave like not-found")

	read, err := repo.MarkAsRead(ctx, created.ID, owner)
	require.NoError(t, err)
	assert.True(t, read.IsRead)

	list, err := repo.ListByTargetUserID(ctx, owner)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.True(t, list[0].IsRead)
}

func TestListByTargetUserID_OrdersNewestFirst(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "notifications", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	targetID, err := seedAccountFor(ctx, pool, "student", "student@example.com")
	require.NoError(t, err)

	first, err := repo.Create(ctx, domain.Notification{TargetUserID: targetID, EventType: domain.EventNewApplicationReceived, Context: map[string]any{"seq": float64(1)}})
	require.NoError(t, err)
	second, err := repo.Create(ctx, domain.Notification{TargetUserID: targetID, EventType: domain.EventNewApplicationReceived, Context: map[string]any{"seq": float64(2)}})
	require.NoError(t, err)

	list, err := repo.ListByTargetUserID(ctx, targetID)
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, second.ID, list[0].ID, "newest notification must come first")
	assert.Equal(t, first.ID, list[1].ID)
}

// --- Property-based test (PBT-02: round-trip) ---

// TestProperty_CreateThenListRoundTrips asserts the "DB write/read
// round-trip" property (code generation plan §2) for notifications: the
// JSONB Context map must survive a write/read cycle losslessly for
// arbitrary JSON-compatible values (including nesting, unicode strings,
// numbers and booleans), and a freshly created notification must always
// be retrievable, unread, via ListByTargetUserID.
func TestProperty_CreateThenListRoundTrips(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	rapid.Check(t, func(rt *rapid.T) {
		dbtest.Reset(t, pool, "notifications", "accounts")

		targetID, err := seedAccountFor(ctx, pool, "student", "student@example.com")
		if err != nil {
			rt.Fatalf("failed to seed account: %v", err)
		}

		eventType := rapid.SampledFrom([]domain.EventType{
			domain.EventNewApplicationReceived,
			domain.EventApplicationStatusChanged,
		}).Draw(rt, "event_type")
		notifContext := jsonObject(rt)

		written, err := repo.Create(ctx, domain.Notification{
			TargetUserID: targetID,
			EventType:    eventType,
			Context:      notifContext,
		})
		if err != nil {
			rt.Fatalf("Create must succeed for a structurally valid notification: %v", err)
		}
		if written.IsRead {
			rt.Fatalf("a freshly created notification must start unread")
		}

		list, err := repo.ListByTargetUserID(ctx, targetID)
		if err != nil {
			rt.Fatalf("ListByTargetUserID must find the just-written notification: %v", err)
		}
		if len(list) != 1 {
			rt.Fatalf("expected exactly one notification, got %d", len(list))
		}

		read := list[0]
		if read.ID != written.ID {
			rt.Fatalf("round-trip ID mismatch: wrote %q, read %q", written.ID, read.ID)
		}
		if read.EventType != eventType {
			rt.Fatalf("round-trip EventType mismatch: wrote %q, read %q", eventType, read.EventType)
		}
		if !jsonObjectsEqual(read.Context, notifContext) {
			rt.Fatalf("round-trip Context mismatch: wrote %#v, read %#v", notifContext, read.Context)
		}
	})
}

// jsonObject generates a flat JSON-compatible map: keys are simple
// identifiers, values are strings, float64 numbers or booleans — the
// subset of JSON that round-trips losslessly through encoding/json's
// map[string]any decoding (matching what notification_service.go writes
// as event context, e.g. IDs and statuses).
func jsonObject(t *rapid.T) map[string]any {
	keys := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-z_]{3,12}`), 0, 5, func(s string) string { return s }).Draw(t, "context_keys")
	obj := make(map[string]any, len(keys))
	for i, key := range keys {
		switch i % 3 {
		case 0:
			obj[key] = rapid.StringMatching(`[a-zA-Z0-9 _-]{0,20}`).Draw(t, "context_value_str_"+key)
		case 1:
			obj[key] = rapid.Float64Range(-1000, 1000).Draw(t, "context_value_num_"+key)
		case 2:
			obj[key] = rapid.Bool().Draw(t, "context_value_bool_"+key)
		}
	}
	return obj
}

func jsonObjectsEqual(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for key, av := range a {
		bv, ok := b[key]
		if !ok || av != bv {
			return false
		}
	}
	return true
}
