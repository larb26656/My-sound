package file

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"time"
)

var ErrUploadIneligible = errors.New("file is not eligible for upload renewal")
var ErrObjectExists = errors.New("object exists; confirm the file")

// Renew issues a new PUT capability for a pending file without changing its policy.
func (s *Service) Renew(ctx context.Context, id string, lifetime time.Duration) (Upload, error) {
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime <= 0 || lifetime > s.MaxLifetime {
		return Upload{}, ErrInvalidPolicy
	}
	token, err := randomID()
	if err != nil {
		return Upload{}, err
	}
	now := s.Now()
	expires := now.Add(lifetime)
	lock := s.fileLock(id)
	lock.Lock()
	defer lock.Unlock()
	var state string
	var deadline int64
	err = s.DB.QueryRowContext(ctx, `SELECT state, confirmation_deadline FROM files WHERE id = ?`, id).Scan(&state, &deadline)
	if errors.Is(err, sql.ErrNoRows) {
		return Upload{}, ErrNotFound
	}
	if err != nil {
		return Upload{}, err
	}
	if state != "pending" || !now.Before(time.Unix(0, deadline)) {
		return Upload{}, ErrUploadIneligible
	}
	if _, err := os.Stat(s.ObjectPath(id)); err == nil {
		return Upload{}, ErrObjectExists
	} else if !errors.Is(err, os.ErrNotExist) {
		return Upload{}, err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO file_put_tokens(token,file_id,expires_at) VALUES(?,?,?)`, token, id, expires.UnixNano())
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: id, URL: "/media/upload/" + id + "?token=" + token, ExpiresAt: expires}, nil
}
