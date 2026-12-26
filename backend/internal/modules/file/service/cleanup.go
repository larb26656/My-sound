package service

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/larb26656/plot/backend/internal/modules/file/domain"
)

// Cleanup removes abandoned uploads and rejected content, retaining metadata on storage errors.
func (s *Service) Cleanup(ctx context.Context) error {
	cleanedAt := s.now()
	now := cleanedAt.UnixNano()
	pendingDeadline := cleanedAt.Add(-s.maxLifetime).UnixNano()
	candidates, err := s.repo.Candidates(ctx, pendingDeadline)
	if err != nil {
		return err
	}
	var result error
	for _, c := range candidates {
		lock := s.fileLock(c.ID)
		if !lock.TryLock() {
			continue
		}
		err := s.db.WithinTransaction(ctx, func(tx context.Context) error {
			eligible, err := s.repo.Eligible(tx, c.ID, pendingDeadline)
			if err != nil || !eligible {
				return err
			}
			if err := s.storage.Remove(c.ID); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove file %s: %w", c.ID, err)
			}
			if c.State == domain.Pending || c.Deadline <= now {
				err = s.repo.Delete(tx, c.ID, string(c.State))
			}
			return err
		})
		lock.Unlock()
		if err != nil {
			result = errors.Join(result, err)
		}
	}

	return result
}
