package refreshtoken

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTokenNotFound = errors.New("refresh token not found or expired")
	ErrTokenReused   = errors.New("refresh token reuse detected, all sessions revoked")
)

// Manager persists refresh tokens in Postgres, same shape as session.Manager
// (internal/session/session.go) but for opaque, rotatable refresh tokens
// instead of the session itself. Tokens are high-entropy random strings —
// never JWTs — so a leaked one reveals nothing and can't be tampered with;
// it's only ever compared against a DB row by its hash.
type Manager struct {
	db  *sql.DB
	ttl time.Duration
}

func NewManager(db *sql.DB, ttl time.Duration) *Manager {
	m := &Manager{db: db, ttl: ttl}
	go m.cleanupLoop()
	return m
}

func generatePlaintext() (string, error) {
	buf := make([]byte, 32) // 256 bits of entropy
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashToken deterministically hashes a presented token for DB lookup.
// SHA-256 (not bcrypt) is correct here: the input already has 256 bits of
// entropy, so there's nothing for a slow KDF to protect against, and a
// fast hash keeps every refresh call cheap.
func hashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

// Create mints a new refresh token for accountID and persists its hash.
// Returns the plaintext token — the ONLY time it exists outside the
// caller's hands. Store the hash, hand the plaintext to the client.
func (m *Manager) Create(ctx context.Context, accountID int) (string, error) {
	plaintext, err := generatePlaintext()
	if err != nil {
		return "", err
	}

	id := uuid.NewString()
	_, err = m.db.ExecContext(
		ctx,
		`insert into refresh_tokens (ID, Account_id, Token_hash, Expires_at) values ($1,$2,$3,$4)`,
		id, accountID, hashToken(plaintext), time.Now().Add(m.ttl),
	)
	if err != nil {
		return "", err
	}

	return plaintext, nil
}

// Rotate redeems a refresh token for a brand-new one in a single operation
// ("refresh token rotation"). If the presented token was already revoked,
// that's treated as a theft signal — every session for that account is
// killed, not just this one request rejected.
func (m *Manager) Rotate(ctx context.Context, presentedToken string) (newToken string, accountID int, err error) {
	hash := hashToken(presentedToken)

	var id string
	var revokedAt sql.NullTime
	var expiresAt time.Time

	row := m.db.QueryRowContext(
		ctx,
		`select ID, Account_id, Expires_at, Revoked_at from refresh_tokens where Token_hash=$1`,
		hash,
	)
	if err := row.Scan(&id, &accountID, &expiresAt, &revokedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, ErrTokenNotFound
		}
		return "", 0, err
	}

	if revokedAt.Valid {
		_, _ = m.db.ExecContext(
			ctx,
			`update refresh_tokens set revoked_at=now() where Account_id=$1 and Revoked_at is null`,
			accountID,
		)
		return "", 0, ErrTokenReused
	}

	if time.Now().After(expiresAt) {
		return "", 0, ErrTokenNotFound
	}

	newToken, err = generatePlaintext()
	if err != nil {
		return "", 0, err
	}
	newID := uuid.NewString()

	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(
		ctx,
		`insert into refresh_tokens (ID, Account_id, Token_hash, Expires_at) values ($1,$2,$3,$4)`,
		newID, accountID, hashToken(newToken), time.Now().Add(m.ttl),
	); err != nil {
		return "", 0, err
	}

	if _, err := tx.ExecContext(
		ctx,
		`update refresh_tokens set revoked_at=now(), replaced_by=$2 where ID=$1`,
		id, newID,
	); err != nil {
		return "", 0, err
	}

	if err := tx.Commit(); err != nil {
		return "", 0, err
	}

	return newToken, accountID, nil
}

// Revoke deletes the token row — used on logout. Idempotent: a token
// that's already gone is not treated as an error.
func (m *Manager) Revoke(ctx context.Context, presentedToken string) error {
	_, err := m.db.ExecContext(ctx, `delete from refresh_tokens where Token_hash=$1`, hashToken(presentedToken))
	return err
}

func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, _ = m.db.ExecContext(ctx, `delete from refresh_tokens where Expires_at < now()`)
		cancel()
	}
}
