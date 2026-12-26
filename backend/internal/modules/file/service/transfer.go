package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
)

// BeginUpload checks metadata and prevents cleanup or renewal from racing with
// the local handler while it writes the object.
func (s *Service) BeginUpload(ctx context.Context, id string) (int64, func(), error) {
	lock := s.fileLock(id)
	lock.Lock()
	release := lock.Unlock
	limit, state, err := s.repo.UploadAccess(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		release()
		return 0, nil, ErrNotFound
	}
	if err != nil {
		release()
		return 0, nil, err
	}
	if state != domain.Pending {
		release()
		return 0, nil, ErrUploadIneligible
	}
	exists, err := s.storage.Exists(id)
	if err != nil {
		release()
		return 0, nil, err
	}
	if exists {
		release()
		return 0, nil, ErrObjectExists
	}
	return limit, release, nil
}

// ReadAccess checks bucket and ready state before the local handler serves bytes.
func (s *Service) ReadAccess(ctx context.Context, id string, bucket Bucket) (string, error) {
	mediaType, err := s.repo.ReadAccess(ctx, id, domain.Bucket(bucket))
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return mediaType, nil
}
