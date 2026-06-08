package service_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/platform/apperror"
	"backend/internal/studentprofile/domain"
	"backend/internal/studentprofile/service"
	"backend/internal/testutil/generators"
)

// fakeProfileRepository is an in-memory stand-in for the pgx-backed
// ProfileRepository, keyed by account ID (mirroring the unique constraint
// on student_profiles.account_id — one profile per account).
type fakeProfileRepository struct {
	mu       sync.Mutex
	byAccount map[string]domain.StudentProfile
	nextID   int
}

func newFakeProfileRepository() *fakeProfileRepository {
	return &fakeProfileRepository{byAccount: map[string]domain.StudentProfile{}}
}

func (f *fakeProfileRepository) Upsert(_ context.Context, profile domain.StudentProfile) (domain.StudentProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	existing, ok := f.byAccount[profile.AccountID]
	if ok {
		profile.ID = existing.ID
	} else {
		f.nextID++
		profile.ID = "profile-" + itoa(f.nextID)
	}
	f.byAccount[profile.AccountID] = profile
	return profile, nil
}

func (f *fakeProfileRepository) FindByAccountID(_ context.Context, accountID string) (domain.StudentProfile, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	profile, ok := f.byAccount[accountID]
	if !ok {
		return domain.StudentProfile{}, service.ErrNotFound
	}
	return profile, nil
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

// --- Example-based tests (PBT-10) ---

func TestSave_CreatesThenUpdatesInPlace(t *testing.T) {
	repo := newFakeProfileRepository()
	svc := service.NewProfileService(repo)
	ctx := context.Background()

	created, err := svc.Save(ctx, service.SaveInput{
		AccountID: "account-1",
		BasicInfo: domain.BasicInfo{Name: "Taro", University: "Tokyo Univ", Year: "B3"},
		Skills:    []string{"Go"},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)

	updated, err := svc.Save(ctx, service.SaveInput{
		AccountID: "account-1",
		BasicInfo: domain.BasicInfo{Name: "Taro Yamada", University: "Tokyo Univ", Year: "B4"},
		Skills:    []string{"Go", "SQL"},
	})
	require.NoError(t, err)

	assert.Equal(t, created.ID, updated.ID, "saving again for the same account edits in place rather than creating a second profile")
	assert.Equal(t, "Taro Yamada", updated.BasicInfo.Name)
}

func TestSave_RequiresAccountID(t *testing.T) {
	svc := service.NewProfileService(newFakeProfileRepository())

	_, err := svc.Save(context.Background(), service.SaveInput{})

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeValidation, appErr.Code)
}

func TestGet_NotFound(t *testing.T) {
	svc := service.NewProfileService(newFakeProfileRepository())

	_, err := svc.Get(context.Background(), "no-such-account")

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeNotFound, appErr.Code)
}

func TestIsComplete_FalseBeforeAnySaveThenTrueAfter(t *testing.T) {
	repo := newFakeProfileRepository()
	svc := service.NewProfileService(repo)
	ctx := context.Background()

	complete, err := svc.IsComplete(ctx, "account-1")
	require.NoError(t, err)
	assert.False(t, complete)

	_, err = svc.Save(ctx, service.SaveInput{AccountID: "account-1", BasicInfo: domain.BasicInfo{Name: "Taro"}})
	require.NoError(t, err)

	complete, err = svc.IsComplete(ctx, "account-1")
	require.NoError(t, err)
	assert.True(t, complete)
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_ProfileCompletenessInvariant asserts business-rules.md §1's
// completeness rule precisely as documented: "complete" if-and-only-if any
// record has ever been saved for the account — independent of which fields
// were filled in (including a profile saved with every optional field
// empty), and stable under repeated saves.
func TestProperty_ProfileCompletenessInvariant(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		repo := newFakeProfileRepository()
		svc := service.NewProfileService(repo)
		ctx := context.Background()
		accountID := rapid.StringMatching(`account-[a-f0-9]{8}`).Draw(t, "account_id")

		before, err := svc.IsComplete(ctx, accountID)
		if err != nil {
			t.Fatalf("IsComplete must not fail before any save: %v", err)
		}
		if before {
			t.Fatalf("profile must be incomplete before any record is saved")
		}

		saveCount := rapid.IntRange(1, 3).Draw(t, "save_count")
		for i := 0; i < saveCount; i++ {
			profile := generators.StudentProfile(t)
			profile.AccountID = accountID
			if _, err := svc.Save(ctx, service.SaveInput{
				AccountID:         accountID,
				BasicInfo:         profile.BasicInfo,
				SelfIntroduction:  profile.SelfIntroduction,
				Skills:            profile.Skills,
				DesiredConditions: profile.DesiredConditions,
			}); err != nil {
				t.Fatalf("save #%d must succeed: %v", i+1, err)
			}

			after, err := svc.IsComplete(ctx, accountID)
			if err != nil {
				t.Fatalf("IsComplete must not fail after a save: %v", err)
			}
			if !after {
				t.Fatalf("profile must be complete immediately after any save (save #%d), regardless of field contents", i+1)
			}
		}
	})
}
