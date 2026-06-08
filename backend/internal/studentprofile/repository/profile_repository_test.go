package repository_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/studentprofile/domain"
	"backend/internal/studentprofile/repository"
	"backend/internal/studentprofile/service"
	"backend/internal/testutil/dbtest"
	"backend/internal/testutil/generators"
)

// seedAccount inserts a minimal account row so student_profiles' foreign
// key (account_id -> accounts.id) is satisfiable, and returns its ID. It
// takes only a context and pool (no *testing.T) so it can be reused from
// inside rapid.Check, which supplies a *rapid.T instead.
func seedAccount(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	var id string
	err := pool.QueryRow(ctx,
		`INSERT INTO accounts (account_type, email, password_hash) VALUES ('student', $1, 'hash') RETURNING id`,
		"student@example.com",
	).Scan(&id)
	return id, err
}

// --- Example-based integration tests (PBT-10) ---

func TestUpsert_CreatesThenUpdatesInPlace(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "student_profiles", "accounts")
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	accountID, err := seedAccount(ctx, pool)
	require.NoError(t, err)

	created, err := repo.Upsert(ctx, domain.StudentProfile{
		AccountID:        accountID,
		BasicInfo:        domain.BasicInfo{Name: "Taro", University: "Sora University", Year: "B3"},
		SelfIntroduction: "Hello",
		Skills:           []string{"Go"},
		DesiredConditions: domain.DesiredConditions{
			Industry: "IT", JobType: "Engineer", Location: "Tokyo",
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)

	updated, err := repo.Upsert(ctx, domain.StudentProfile{
		AccountID:        accountID,
		BasicInfo:        domain.BasicInfo{Name: "Taro Yamada", University: "Sora University", Year: "B4"},
		SelfIntroduction: "Hello again",
		Skills:           []string{"Go", "SQL"},
		DesiredConditions: domain.DesiredConditions{
			Industry: "IT", JobType: "Engineer", Location: "Osaka",
		},
	})
	require.NoError(t, err)

	assert.Equal(t, created.ID, updated.ID, "upserting again for the same account must edit in place")
	assert.Equal(t, "Taro Yamada", updated.BasicInfo.Name)
	assert.ElementsMatch(t, []string{"Go", "SQL"}, updated.Skills)
}

func TestFindByAccountID_NotFoundReturnsServiceSentinel(t *testing.T) {
	pool := dbtest.Pool(t)
	dbtest.Reset(t, pool, "student_profiles", "accounts")
	repo := repository.NewRepository(pool)

	_, err := repo.FindByAccountID(context.Background(), "ffffffff-ffff-ffff-ffff-ffffffffffff")

	require.ErrorIs(t, err, service.ErrNotFound)
}

// --- Property-based test (PBT-02: round-trip) ---

// TestProperty_UpsertThenFindRoundTrips asserts the "DB write/read
// round-trip" property identified in the code generation plan §2:
// for arbitrary, structurally valid student profiles (including JSONB
// sub-structures and TEXT[] skills with edge cases like empty slices and
// unicode text), Upsert followed by FindByAccountID returns a value
// observationally equal to what was written — proving the JSON
// marshal/unmarshal and array round-trip through PostgreSQL is lossless.
func TestProperty_UpsertThenFindRoundTrips(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := context.Background()
	repo := repository.NewRepository(pool)

	rapid.Check(t, func(rt *rapid.T) {
		dbtest.Reset(t, pool, "student_profiles", "accounts")

		accountID, err := seedAccount(ctx, pool)
		if err != nil {
			rt.Fatalf("failed to seed account: %v", err)
		}

		profile := generators.StudentProfile(rt)
		profile.AccountID = accountID

		written, err := repo.Upsert(ctx, profile)
		if err != nil {
			rt.Fatalf("Upsert must succeed for a structurally valid profile: %v", err)
		}

		read, err := repo.FindByAccountID(ctx, accountID)
		if err != nil {
			rt.Fatalf("FindByAccountID must find the just-written profile: %v", err)
		}

		if read.ID != written.ID {
			rt.Fatalf("round-trip ID mismatch: wrote %q, read %q", written.ID, read.ID)
		}
		if read.BasicInfo != profile.BasicInfo {
			rt.Fatalf("round-trip BasicInfo mismatch: wrote %+v, read %+v", profile.BasicInfo, read.BasicInfo)
		}
		if read.DesiredConditions != profile.DesiredConditions {
			rt.Fatalf("round-trip DesiredConditions mismatch: wrote %+v, read %+v", profile.DesiredConditions, read.DesiredConditions)
		}
		if read.SelfIntroduction != profile.SelfIntroduction {
			rt.Fatalf("round-trip SelfIntroduction mismatch: wrote %q, read %q", profile.SelfIntroduction, read.SelfIntroduction)
		}
		if !equalSkillSets(read.Skills, profile.Skills) {
			rt.Fatalf("round-trip Skills mismatch: wrote %v, read %v", profile.Skills, read.Skills)
		}
	})
}

func equalSkillSets(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, s := range a {
		seen[s]++
	}
	for _, s := range b {
		seen[s]--
	}
	for _, count := range seen {
		if count != 0 {
			return false
		}
	}
	return true
}
