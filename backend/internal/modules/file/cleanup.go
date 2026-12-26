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
	rows, err := s.DB.QueryContext(ctx, `SELECT f.id, f.state, f.confirmation_deadline FROM files f WHERE f.state = 'rejected' OR (f.state = 'pending' AND f.confirmation_deadline <= ? AND NOT EXISTS (SELECT 1 FROM file_put_tokens t WHERE t.file_id = f.id AND t.expires_at > ?))`, now, now)
	if err != nil {
		return err
	}
	type candidate struct {
		id, state string
		deadline  int64
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.state, &c.deadline); err != nil {
			rows.Close()
			return err
		}
		candidates = append(candidates, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var result error
	for _, c := range candidates {
		lock := s.fileLock(c.id)
		if !lock.TryLock() {
			continue
		}
		err := s.DB.WithinTransaction(ctx, func(tx context.Context) error {
			var eligible int
			err := s.DB.QueryRowContext(tx, `SELECT COUNT(*) FROM files f WHERE f.id = ? AND (f.state = 'rejected' OR (f.state = 'pending' AND f.confirmation_deadline <= ? AND NOT EXISTS (SELECT 1 FROM file_put_tokens t WHERE t.file_id = f.id AND t.expires_at > ?)))`, c.id, now, now).Scan(&eligible)
			if err != nil || eligible == 0 {
				return err
			}
			if err := os.Remove(s.ObjectPath(c.id)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove file %s: %w", c.id, err)
			}
			if c.state == "pending" || c.deadline <= now {
				_, err = s.DB.ExecContext(tx, `DELETE FROM files WHERE id = ? AND state = ?`, c.id, c.state)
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
