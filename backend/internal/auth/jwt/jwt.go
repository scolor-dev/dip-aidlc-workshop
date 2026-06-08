// Package jwt issues and verifies the JWT access tokens used for stateless
// authentication, per nfr-design/nfr-design-patterns.md §4 (standard
// middleware-based JWT authentication). It is shared between the Auth
// service (which issues tokens at login) and the HTTP authentication
// middleware (which verifies them on every protected request).
package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"backend/internal/auth/domain"
)

// ErrInvalidToken is returned when a token is malformed, expired, or
// signed with an unexpected algorithm/key.
var ErrInvalidToken = errors.New("invalid or expired token")

// DefaultTTL is how long an issued access token remains valid.
const DefaultTTL = 24 * time.Hour

// Claims is the authenticated identity carried inside the token, and the
// shape that flows from Issue back through Parse (round-trip property).
type Claims struct {
	AccountID   string
	AccountType domain.AccountType
}

type registeredClaims struct {
	AccountID   string             `json:"account_id"`
	AccountType domain.AccountType `json:"account_type"`
	jwt.RegisteredClaims
}

// Issuer issues and verifies JWT access tokens using a single shared secret
// (HMAC-SHA256), as decided in tech-stack-decisions.md.
type Issuer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewIssuer builds an Issuer from the configured JWT secret.
func NewIssuer(secret string) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: DefaultTTL, now: time.Now}
}

// Issue creates a signed JWT encoding the given claims.
func (i *Issuer) Issue(claims Claims) (string, error) {
	now := i.now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, registeredClaims{
		AccountID:   claims.AccountID,
		AccountType: claims.AccountType,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
	})

	signed, err := token.SignedString(i.secret)
	if err != nil {
		return "", err
	}
	return signed, nil
}

// Parse verifies a token's signature and expiry and returns the claims that
// were originally issued. Parse(Issue(c)) == c is the round-trip property
// verified by the property-based tests for this package.
func (i *Issuer) Parse(tokenString string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(tokenString, &registeredClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return i.secret, nil
	})
	if err != nil || !parsed.Valid {
		return Claims{}, ErrInvalidToken
	}

	claims, ok := parsed.Claims.(*registeredClaims)
	if !ok {
		return Claims{}, ErrInvalidToken
	}

	return Claims{AccountID: claims.AccountID, AccountType: claims.AccountType}, nil
}
