package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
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
	token, err := randomID()
	if err != nil {
		return Download{}, err
	}
	expires := s.now().Add(lifetime)
	err = s.repo.AddGet(ctx, token, id, expires.UnixNano())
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
		media, _, err = s.repo.ReadAccess(r.Context(), id, "", false)
	case strings.HasPrefix(r.URL.Path, "/media/private/"):
		id = strings.TrimPrefix(r.URL.Path, "/media/private/")
		var expires int64
		media, expires, err = s.repo.ReadAccess(r.Context(), id, r.URL.Query().Get("token"), true)
		if err == nil && !s.now().Before(time.Unix(0, expires)) {
			err = ErrNotFound
		}
	default:
		err = ErrNotFound
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := s.storage.Open(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", media)
	http.ServeContent(w, r, "", time.Time{}, f)
}
