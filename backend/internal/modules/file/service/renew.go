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
	token, err := randomID()
	if err != nil {
		return Upload{}, err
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
	err = s.repo.AddPut(ctx, token, id, expires.UnixNano())
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: id, URL: "/media/upload/" + id + "?token=" + token, ExpiresAt: expires}, nil
}
