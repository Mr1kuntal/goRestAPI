package session

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

var ErrSessionNotFound = errors.New("session not found or expired")

type Session struct {
	AccountID int
	Email     string
	Role      string
	ExpiresAt time.Time
}

type Manager struct {
	db  *sql.DB
	ttl time.Duration
}

func NewManager(db *sql.DB, ttl time.Duration) *Manager {
	m := &Manager{db: db, ttl: ttl}
	go m.cleanupLoop()
	return m
}

func generateID() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func (m *Manager) Create(ctx context.Context, accountID int, email, role string) (string, error) {
	id, err := generateID()
	if err != nil {
		return "", err
	}

	_, err = m.db.ExecContext(
		ctx,
		`insert into sessions (ID, Account_id, Email, Role, Expires_at) values ($1,$2,$3,$4,$5)`,
		id, accountID, email, role, time.Now().Add(m.ttl),
	)
	if err != nil {
		return "", err
	}

	return id, nil
}

func (m *Manager) Get(ctx context.Context, id string) (Session, error) {
	var sess Session

	row := m.db.QueryRowContext(
		ctx,
		`select Account_id, Email, Role, Expires_at from sessions where ID=$1`,
		id,
	)

	if err := row.Scan(&sess.AccountID, &sess.Email, &sess.Role, &sess.ExpiresAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, err
	}

	if time.Now().After(sess.ExpiresAt) {
		_ = m.Delete(ctx, id)
		return Session{}, ErrSessionNotFound
	}

	return sess, nil
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	_, err := m.db.ExecContext(ctx, `delete from sessions where ID=$1`, id)
	return err
}

func (m *Manager) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, _ = m.db.ExecContext(ctx, `delete from sessions where Expires_at < now()`)
		cancel()
	}
}