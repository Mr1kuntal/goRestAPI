package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidToken = errors.New("invalid or expired access token")

// Claims mirrors what the old session.Session carried (AccountID, Email,
// Role) — same three fields the rest of the app already depends on via
// middleware.ClaimsFromContext, just delivered in a signed JWT instead of
// a DB-backed session lookup.
type Claims struct {
	jwt.RegisteredClaims
	AccountID int    `json:"accountId"`
	Email     string `json:"email"`
	Role      string `json:"role"`
}

// Manager mints and validates access tokens. Stateless and safe to share
// across goroutines — hold one instance for the life of the process.
type Manager struct {
	secret    []byte
	issuer    string
	accessTTL time.Duration
}

func NewManager(secret []byte, issuer string, accessTTL time.Duration) *Manager {
	return &Manager{secret: secret, issuer: issuer, accessTTL: accessTTL}
}

// GenerateAccessToken mints a short-lived JWT. It cannot be revoked once
// issued — that's what the DB-backed refresh token (internal/refreshtoken)
// is for. Keep accessTTL short.
func (m *Manager) GenerateAccessToken(accountID int, email, role string) (string, time.Time, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(m.accessTTL)

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", accountID),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
		AccountID: accountID,
		Email:     email,
		Role:      role,
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

// ParseAccessToken validates signature, expiry, and issuer, and pins the
// signing method — refusing to trust "alg" from the token itself is what
// blocks the classic alg-confusion attack.
func (m *Manager) ParseAccessToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	tok, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	},
		jwt.WithIssuer(m.issuer),
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if !tok.Valid {
		return nil, ErrInvalidToken
	}
	return claims, nil
}
