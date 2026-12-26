package file

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// Cleanup removes abandoned uploads and rejected content, retaining metadata on storage errors.
func (s *Service) Cleanup(ctx context.Context) error {
	now := s.Now().UnixNano()
	candidates, err := s.repo.Candidates(ctx, now)
	if err != nil {
		return err
	}
	var result error
	for _, c := range candidates {
		lock := s.fileLock(c.ID)
		if !lock.TryLock() {
			continue
		}
		err := s.DB.WithinTransaction(ctx, func(tx context.Context) error {
			eligible, err := s.repo.Eligible(tx, c.ID, now)
			if err != nil || !eligible {
				return err
			}
			if err := s.storage.Remove(c.ID); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove file %s: %w", c.ID, err)
			}
			if c.State == "pending" || c.Deadline <= now {
				err = s.repo.Delete(tx, c.ID, c.State)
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
