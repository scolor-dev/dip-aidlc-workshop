// Package service implements the Auth module's business logic: account
// registration and login (US-S1, US-C1), per
// aidlc-docs/construction/backend-api/functional-design/business-logic-model.md §Auth.
package service

import (
	"context"
	"strings"

	"backend/internal/auth/domain"
	"backend/internal/auth/jwt"
	"backend/internal/platform/apperror"
)

// AccountRepository persists and retrieves Account records. Implemented by
// the repository layer (pgx-backed) and satisfied by fakes in unit tests.
type AccountRepository interface {
	Create(ctx context.Context, account domain.Account) (domain.Account, error)
	FindByEmail(ctx context.Context, email string) (domain.Account, error)
	FindByID(ctx context.Context, id string) (domain.Account, error)
}

// TokenIssuer issues access tokens for authenticated accounts.
type TokenIssuer interface {
	Issue(claims jwt.Claims) (string, error)
}

// AuthService implements registration and login for both student and
// company accounts (the only difference being AccountType).
type AuthService struct {
	accounts AccountRepository
	tokens   TokenIssuer
}

// NewAuthService builds an AuthService.
func NewAuthService(accounts AccountRepository, tokens TokenIssuer) *AuthService {
	return &AuthService{accounts: accounts, tokens: tokens}
}

// RegisterInput carries the data required to create a new account.
type RegisterInput struct {
	AccountType domain.AccountType
	Email       string
	Password    string
}

// Register creates a new account with a hashed password, enforcing the
// "one email, one account" invariant (business-rules.md §6).
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (domain.Account, error) {
	email := normalizeEmail(in.Email)

	if !in.AccountType.Valid() {
		return domain.Account{}, apperror.New(apperror.CodeValidation, "account_type must be 'student' or 'company'")
	}
	if email == "" {
		return domain.Account{}, apperror.New(apperror.CodeValidation, "email is required")
	}
	if len(in.Password) == 0 {
		return domain.Account{}, apperror.New(apperror.CodeValidation, "password is required")
	}

	if _, err := s.accounts.FindByEmail(ctx, email); err == nil {
		return domain.Account{}, apperror.New(apperror.CodeConflict, "an account with this email already exists")
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return domain.Account{}, apperror.Wrap(apperror.CodeInternal, "failed to hash password", err)
	}

	created, err := s.accounts.Create(ctx, domain.Account{
		AccountType:  in.AccountType,
		Email:        email,
		PasswordHash: hash,
	})
	if err != nil {
		return domain.Account{}, apperror.Wrap(apperror.CodeInternal, "failed to create account", err)
	}

	return created, nil
}

// LoginInput carries login credentials.
type LoginInput struct {
	Email    string
	Password string
}

// LoginResult carries the authenticated account and its issued access token.
type LoginResult struct {
	Account domain.Account
	Token   string
}

// Login verifies credentials and, on success, issues a JWT access token
// carrying the account's identity and type.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (LoginResult, error) {
	email := normalizeEmail(in.Email)

	account, err := s.accounts.FindByEmail(ctx, email)
	if err != nil {
		return LoginResult{}, apperror.New(apperror.CodeUnauthorized, "invalid email or password")
	}

	if !VerifyPassword(account.PasswordHash, in.Password) {
		return LoginResult{}, apperror.New(apperror.CodeUnauthorized, "invalid email or password")
	}

	token, err := s.tokens.Issue(jwt.Claims{AccountID: account.ID, AccountType: account.AccountType})
	if err != nil {
		return LoginResult{}, apperror.Wrap(apperror.CodeInternal, "failed to issue access token", err)
	}

	return LoginResult{Account: account, Token: token}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
