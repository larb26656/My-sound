package domain

import (
	"time"

	"github.com/google/uuid"
)

// Session is one login of the Reader on a particular client.
type Session struct {
	id        uuid.UUID
	createdAt time.Time
	revokedAt *time.Time
}

// NewSession starts a new Session at now.
func NewSession(now time.Time) *Session {
	return &Session{
		id:        uuid.New(),
		createdAt: now.UTC(),
	}
}

// Revoke marks the Session revoked at now. Idempotent when already revoked.
func (s *Session) Revoke(now time.Time) {
	if s.revokedAt != nil {
		return
	}
	t := now.UTC()
	s.revokedAt = &t
}

// Revoked reports whether the Session has been revoked.
func (s *Session) Revoked() bool {
	return s.revokedAt != nil
}

// RefreshToken is one opaque refresh credential belonging to a Session.
type RefreshToken struct {
	id           uuid.UUID
	sessionID    uuid.UUID
	tokenHash    string
	expiresAt    time.Time
	replacedByID *uuid.UUID
	createdAt    time.Time
}

// NewRefreshToken creates a current refresh token row for a Session.
func NewRefreshToken(sessionID uuid.UUID, tokenHash string, expiresAt, now time.Time) *RefreshToken {
	return &RefreshToken{
		id:        uuid.New(),
		sessionID: sessionID,
		tokenHash: tokenHash,
		expiresAt: expiresAt.UTC(),
		createdAt: now.UTC(),
	}
}

// Current reports whether this refresh token is still the active one.
func (t *RefreshToken) Current() bool {
	return t.replacedByID == nil
}

// MarkReplaced records that this token was rotated to nextID.
func (t *RefreshToken) MarkReplaced(nextID uuid.UUID) {
	id := nextID
	t.replacedByID = &id
}

// Expired reports whether the refresh token is past expiresAt at now.
func (t *RefreshToken) Expired(now time.Time) bool {
	return !now.UTC().Before(t.expiresAt)
}

// StoredSession and StoredRefreshToken carry persisted state into the domain.
type StoredSession struct {
	ID        uuid.UUID
	CreatedAt time.Time
	RevokedAt *time.Time
}
type StoredRefreshToken struct {
	ID, SessionID uuid.UUID
	TokenHash     string
	ExpiresAt     time.Time
	ReplacedByID  *uuid.UUID
	CreatedAt     time.Time
}

func RestoreSession(v StoredSession) *Session {
	s := &Session{id: v.ID, createdAt: v.CreatedAt}
	if v.RevokedAt != nil {
		t := *v.RevokedAt
		s.revokedAt = &t
	}
	return s
}

func RestoreRefreshToken(v StoredRefreshToken) *RefreshToken {
	t := &RefreshToken{id: v.ID, sessionID: v.SessionID, tokenHash: v.TokenHash, expiresAt: v.ExpiresAt, createdAt: v.CreatedAt}
	if v.ReplacedByID != nil {
		id := *v.ReplacedByID
		t.replacedByID = &id
	}
	return t
}
func (s *Session) ID() uuid.UUID        { return s.id }
func (s *Session) CreatedAt() time.Time { return s.createdAt }
func (s *Session) RevokedAt() *time.Time {
	if s.revokedAt == nil {
		return nil
	}
	t := *s.revokedAt
	return &t
}
func (t *RefreshToken) ID() uuid.UUID        { return t.id }
func (t *RefreshToken) SessionID() uuid.UUID { return t.sessionID }
func (t *RefreshToken) TokenHash() string    { return t.tokenHash }
func (t *RefreshToken) ExpiresAt() time.Time { return t.expiresAt }
func (t *RefreshToken) CreatedAt() time.Time { return t.createdAt }
func (t *RefreshToken) ReplacedByID() *uuid.UUID {
	if t.replacedByID == nil {
		return nil
	}
	id := *t.replacedByID
	return &id
}
