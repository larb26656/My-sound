package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
	"github.com/larb26656/plot/backend/internal/modules/file/domain"
)

// PublicURL returns a same-origin URL for a ready public file.
func (s *Service) PublicURL(ctx context.Context, id string) (string, error) {
	bucket, state, err := s.repo.ReadPolicy(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !(domain.File{Bucket: bucket, State: state}).CanRead(domain.Public)) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return "/media/public/" + id, nil
}

// Download is a short-lived capability for reading a private file.
type Download = fileapi.Download

// PresignGET issues a file-specific, time-limited private read capability.
func (s *Service) PresignGET(ctx context.Context, id string, lifetime time.Duration) (Download, error) {
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime < 0 || lifetime > s.maxLifetime {
		return Download{}, ErrInvalidPolicy
	}
	bucket, state, err := s.repo.ReadPolicy(ctx, id)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !(domain.File{Bucket: bucket, State: state}).CanRead(domain.Private)) {
		return Download{}, ErrNotFound
	}
	if err != nil {
		return Download{}, err
	}
	expires := s.now().Add(lifetime)
	target, err := s.storage.PresignGet(id, expires)
	if err != nil {
		return Download{}, err
	}
	return Download{URL: target.URL, ExpiresAt: target.ExpiresAt}, nil
}
