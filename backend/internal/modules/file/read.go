package file

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"
)

// PublicURL returns a same-origin URL for a ready public file.
func (s *Service) PublicURL(ctx context.Context, id string) (string, error) {
	var bucket, state string
	err := s.DB.QueryRowContext(ctx, `SELECT bucket,state FROM files WHERE id=?`, id).Scan(&bucket, &state)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (bucket != string(Public) || state != "ready")) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return "/media/public/" + id, nil
}

// Download is a short-lived capability for reading a private file.
type Download struct {
	URL       string
	ExpiresAt time.Time
}

// PresignGET issues a file-specific, time-limited private read capability.
func (s *Service) PresignGET(ctx context.Context, id string, lifetime time.Duration) (Download, error) {
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime < 0 || lifetime > s.MaxLifetime {
		return Download{}, ErrInvalidPolicy
	}
	var bucket, state string
	err := s.DB.QueryRowContext(ctx, `SELECT bucket,state FROM files WHERE id=?`, id).Scan(&bucket, &state)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && (bucket != string(Private) || state != "ready")) {
		return Download{}, ErrNotFound
	}
	if err != nil {
		return Download{}, err
	}
	token, err := randomID()
	if err != nil {
		return Download{}, err
	}
	expires := s.Now().Add(lifetime)
	_, err = s.DB.ExecContext(ctx, `INSERT INTO file_get_tokens(token,file_id,expires_at) VALUES(?,?,?)`, token, id, expires.UnixNano())
	if err != nil {
		return Download{}, err
	}
	return Download{URL: "/media/private/" + id + "?token=" + token, ExpiresAt: expires}, nil
}

func (s *Service) serveRead(w http.ResponseWriter, r *http.Request) {
	var id, media string
	var err error
	switch {
	case strings.HasPrefix(r.URL.Path, "/media/public/"):
		id = strings.TrimPrefix(r.URL.Path, "/media/public/")
		err = s.DB.QueryRowContext(r.Context(), `SELECT verified_media_type FROM files WHERE id=? AND bucket='public' AND state='ready'`, id).Scan(&media)
	case strings.HasPrefix(r.URL.Path, "/media/private/"):
		id = strings.TrimPrefix(r.URL.Path, "/media/private/")
		var expires int64
		err = s.DB.QueryRowContext(r.Context(), `SELECT f.verified_media_type,t.expires_at FROM files f JOIN file_get_tokens t ON t.file_id=f.id WHERE f.id=? AND f.bucket='private' AND f.state='ready' AND t.token=?`, id, r.URL.Query().Get("token")).Scan(&media, &expires)
		if err == nil && !s.Now().Before(time.Unix(0, expires)) {
			err = ErrNotFound
		}
	default:
		err = ErrNotFound
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(s.ObjectPath(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", media)
	http.ServeContent(w, r, "", time.Time{}, f)
}
