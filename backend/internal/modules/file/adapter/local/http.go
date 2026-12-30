package local

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

// ServeHTTP handles /media/{fileID} PUT and GET requests and path-based
// /media/{bucket}/{objectKey} GET requests. Lookups must return current state
// and policy for every request, including range requests.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fileID, bucket, objectKey, ok := parseMediaRequest(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPut && r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if r.Method == http.MethodPut {
		s.mu.RLock()
		defer s.mu.RUnlock()
	}
	file, err := s.resolve(r.Context(), fileID, bucket, objectKey)
	if err != nil || !validLocation(file.Location) {
		http.NotFound(w, r)
		return
	}
	if fileID != "" && file.Location.FileID != fileID {
		http.NotFound(w, r)
		return
	}
	if bucket != "" && (file.Location.Bucket != bucket || file.Location.ObjectKey != objectKey) {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPut {
		limit, ok := s.authorized(r, file.Location)
		if !ok || file.State != domain.Pending || limit <= 0 || file.ByteLimit <= 0 || limit > file.ByteLimit {
			http.Error(w, "upload not authorized", http.StatusForbidden)
			return
		}
		s.put(w, r, file.Location, limit)
		return
	}
	if file.State != domain.Ready {
		http.NotFound(w, r)
		return
	}
	if !file.Public {
		if _, ok := s.authorized(r, file.Location); !ok {
			http.Error(w, "read not authorized", http.StatusForbidden)
			return
		}
	}
	s.serve(w, r, file)
}

func parseMediaRequest(path string) (fileID, bucket, objectKey string, ok bool) {
	if !strings.HasPrefix(path, "/media/") {
		return "", "", "", false
	}
	rest := strings.TrimPrefix(path, "/media/")
	if rest == "" || strings.Contains(rest, `\`) {
		return "", "", "", false
	}
	if !strings.Contains(rest, "/") {
		if _, err := uuid.Parse(rest); err != nil {
			return "", "", "", false
		}
		return rest, "", "", true
	}
	bucket, objectKey, found := strings.Cut(rest, "/")
	if !found || !validBucket(bucket) || !validObjectKey(objectKey) {
		return "", "", "", false
	}
	return "", bucket, objectKey, true
}

func (s *Store) resolve(ctx context.Context, fileID, bucket, objectKey string) (File, error) {
	if fileID != "" {
		return s.lookup(ctx, fileID)
	}
	if s.lookupLocation == nil {
		return File{}, errors.New("location lookup is required")
	}
	return s.lookupLocation(ctx, bucket, objectKey)
}

func (s *Store) put(w http.ResponseWriter, r *http.Request, file repository.FileLocation, limit int64) {
	if r.ContentLength > limit {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	path, err := s.stagingPath(file)
	if err != nil {
		http.Error(w, "invalid location", http.StatusBadRequest)
		return
	}
	tmp, err := os.CreateTemp(filepath.Join(s.root, "staging"), ".upload-*")
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	n, copyErr := io.Copy(tmp, io.LimitReader(r.Body, limit+1))
	closeErr := tmp.Close()
	if n > limit {
		http.Error(w, "upload too large", http.StatusRequestEntityTooLarge)
		return
	}
	if copyErr != nil || closeErr != nil || r.Context().Err() != nil || (r.ContentLength >= 0 && n != r.ContentLength) {
		http.Error(w, "upload incomplete", http.StatusBadRequest)
		return
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			http.Error(w, "object already exists", http.StatusConflict)
		} else {
			http.Error(w, "storage error", http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Store) serve(w http.ResponseWriter, r *http.Request, file File) {
	path, err := s.existingPath(file.Location)
	if errors.Is(err, repository.ErrObjectNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		http.Error(w, "storage error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", file.MediaType)
	if file.Public && file.Location.Bucket == "public" {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	http.ServeContent(w, r, "", info.ModTime(), f)
}
