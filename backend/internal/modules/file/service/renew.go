package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
)

// Renew issues a new PUT capability for a pending file without changing its policy.
func (s *Service) Renew(ctx context.Context, id string, lifetime time.Duration) (Upload, error) {
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime <= 0 || lifetime > s.maxLifetime {
		return Upload{}, ErrInvalidPolicy
	}
	now := s.now()
	expires := now.Add(lifetime)
	lock := s.fileLock(id)
	lock.Lock()
	defer lock.Unlock()
	state, deadline, err := s.repo.Renewal(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Upload{}, ErrNotFound
	}
	if err != nil {
		return Upload{}, err
	}
	if !(domain.File{ID: id, State: state, ConfirmationDeadline: time.Unix(0, deadline)}).CanRenew(now) {
		return Upload{}, ErrUploadIneligible
	}
	exists, err := s.storage.Exists(id)
	if err != nil {
		return Upload{}, err
	}
	if exists {
		return Upload{}, ErrObjectExists
	}
	target, err := s.storage.PresignPut(id, expires)
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: id, URL: target.URL, ExpiresAt: target.ExpiresAt}, nil
}
