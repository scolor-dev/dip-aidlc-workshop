// Package domain defines the Account entity shared by students and companies.
// See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §1
package domain

import "time"

// AccountType distinguishes student accounts from company accounts.
type AccountType string

const (
	AccountTypeStudent AccountType = "student"
	AccountTypeCompany AccountType = "company"
)

// Valid reports whether the AccountType is one of the known values.
func (t AccountType) Valid() bool {
	return t == AccountTypeStudent || t == AccountTypeCompany
}

// Account is the shared login identity for both students and companies.
type Account struct {
	ID           string
	AccountType  AccountType
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}
