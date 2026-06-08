package service_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"backend/internal/auth/domain"
	"backend/internal/auth/jwt"
	"backend/internal/auth/service"
	"backend/internal/platform/apperror"
	"backend/internal/testutil/generators"
)

// fakeAccountRepository is an in-memory stand-in for the pgx-backed
// AccountRepository, keyed by normalized email (mirroring the unique index
// on lower(email) — migration 0001).
type fakeAccountRepository struct {
	mu       sync.Mutex
	byEmail  map[string]domain.Account
	byID     map[string]domain.Account
	nextID   int
}

func newFakeAccountRepository() *fakeAccountRepository {
	return &fakeAccountRepository{byEmail: map[string]domain.Account{}, byID: map[string]domain.Account{}}
}

var errAccountNotFound = errors.New("account not found")

func (f *fakeAccountRepository) Create(_ context.Context, account domain.Account) (domain.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	key := strings.ToLower(account.Email)
	if _, exists := f.byEmail[key]; exists {
		return domain.Account{}, errors.New("unique constraint violation: accounts.email")
	}

	f.nextID++
	account.ID = "account-" + itoa(f.nextID)
	f.byEmail[key] = account
	f.byID[account.ID] = account
	return account, nil
}

func (f *fakeAccountRepository) FindByEmail(_ context.Context, email string) (domain.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	account, ok := f.byEmail[strings.ToLower(email)]
	if !ok {
		return domain.Account{}, errAccountNotFound
	}
	return account, nil
}

func (f *fakeAccountRepository) FindByID(_ context.Context, id string) (domain.Account, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	account, ok := f.byID[id]
	if !ok {
		return domain.Account{}, errAccountNotFound
	}
	return account, nil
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

// fakeTokenIssuer wraps the real JWT issuer so tests exercise genuine
// claim encoding without depending on a fixed secret.
type fakeTokenIssuer struct {
	issuer *jwt.Issuer
}

func (f *fakeTokenIssuer) Issue(claims jwt.Claims) (string, error) {
	return f.issuer.Issue(claims)
}

func newService() (*service.AuthService, *fakeAccountRepository) {
	repo := newFakeAccountRepository()
	issuer := &fakeTokenIssuer{issuer: jwt.NewIssuer("test-secret-value-not-for-prod")}
	return service.NewAuthService(repo, issuer), repo
}

// --- Example-based tests (PBT-10: complementary to property-based tests) ---

func TestRegister_Success(t *testing.T) {
	svc, _ := newService()

	account, err := svc.Register(context.Background(), service.RegisterInput{
		AccountType: domain.AccountTypeStudent,
		Email:       "  Student@Example.com ",
		Password:    "correct horse battery staple",
	})

	require.NoError(t, err)
	assert.Equal(t, "student@example.com", account.Email, "email is normalized to lowercase/trimmed")
	assert.NotEmpty(t, account.ID)
	assert.NotEqual(t, "correct horse battery staple", account.PasswordHash, "password must never be stored in plaintext")
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, _ := newService()
	ctx := context.Background()
	in := service.RegisterInput{AccountType: domain.AccountTypeCompany, Email: "company@example.com", Password: "password123"}

	_, err := svc.Register(ctx, in)
	require.NoError(t, err)

	_, err = svc.Register(ctx, in)
	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeConflict, appErr.Code)
}

func TestRegister_InvalidAccountType(t *testing.T) {
	svc, _ := newService()

	_, err := svc.Register(context.Background(), service.RegisterInput{
		AccountType: "admin",
		Email:       "someone@example.com",
		Password:    "password123",
	})

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeValidation, appErr.Code)
}

func TestLogin_Success(t *testing.T) {
	svc, _ := newService()
	ctx := context.Background()
	_, err := svc.Register(ctx, service.RegisterInput{
		AccountType: domain.AccountTypeStudent,
		Email:       "student@example.com",
		Password:    "password123",
	})
	require.NoError(t, err)

	result, err := svc.Login(ctx, service.LoginInput{Email: "Student@Example.com", Password: "password123"})

	require.NoError(t, err)
	assert.NotEmpty(t, result.Token)
	assert.Equal(t, "student@example.com", result.Account.Email)
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, _ := newService()
	ctx := context.Background()
	_, err := svc.Register(ctx, service.RegisterInput{
		AccountType: domain.AccountTypeStudent,
		Email:       "student@example.com",
		Password:    "password123",
	})
	require.NoError(t, err)

	_, err = svc.Login(ctx, service.LoginInput{Email: "student@example.com", Password: "wrong-password"})

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeUnauthorized, appErr.Code)
}

func TestLogin_UnknownEmail(t *testing.T) {
	svc, _ := newService()

	_, err := svc.Login(context.Background(), service.LoginInput{Email: "nobody@example.com", Password: "password123"})

	require.Error(t, err)
	var appErr *apperror.AppError
	require.True(t, errors.As(err, &appErr))
	assert.Equal(t, apperror.CodeUnauthorized, appErr.Code, "unknown-email and wrong-password must be indistinguishable to the caller")
}

// --- Property-based tests (PBT-03: invariants) ---

// TestProperty_EmailUniquenessInvariant asserts business-rules.md §6's
// "one email, one account" invariant: registering two accounts whose
// emails normalize to the same value always yields exactly one success,
// regardless of casing/whitespace variation or which account type is used.
func TestProperty_EmailUniquenessInvariant(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		svc, _ := newService()
		ctx := context.Background()

		baseEmail := generators.Email(t)
		variant := emailCaseVariant(t, baseEmail)

		typeA := rapid.SampledFrom([]domain.AccountType{domain.AccountTypeStudent, domain.AccountTypeCompany}).Draw(t, "type_a")
		typeB := rapid.SampledFrom([]domain.AccountType{domain.AccountTypeStudent, domain.AccountTypeCompany}).Draw(t, "type_b")
		password := generators.Password(t)

		_, errFirst := svc.Register(ctx, service.RegisterInput{AccountType: typeA, Email: baseEmail, Password: password})
		_, errSecond := svc.Register(ctx, service.RegisterInput{AccountType: typeB, Email: variant, Password: password})

		if errFirst != nil {
			t.Fatalf("first registration with a freshly generated email must succeed, got: %v", errFirst)
		}

		if errSecond == nil {
			t.Fatalf("second registration with email %q (normalizes same as %q) must be rejected", variant, baseEmail)
		}
		var appErr *apperror.AppError
		if !errors.As(errSecond, &appErr) || appErr.Code != apperror.CodeConflict {
			t.Fatalf("expected CodeConflict for duplicate normalized email, got: %v", errSecond)
		}
	})
}

// emailCaseVariant produces an email that normalizes identically to the
// input but differs in surface form (case and surrounding whitespace),
// exercising AuthService's normalizeEmail step.
func emailCaseVariant(t *rapid.T, email string) string {
	if rapid.Bool().Draw(t, "uppercase_variant") {
		email = strings.ToUpper(email)
	}
	if rapid.Bool().Draw(t, "padded_variant") {
		email = "  " + email + "  "
	}
	return email
}
