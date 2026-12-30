// Package local stores file bytes in a persistent local directory.
package local

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

// File describes the current File record and its bucket's read policy.
type File struct {
	Location  repository.FileLocation
	State     domain.State
	ByteLimit int64
	MediaType string
	Public    bool
}

// Lookup resolves a File ID against the authoritative File records and bucket policy.
// It must return an error for an absent File.
type Lookup func(context.Context, string) (File, error)

// LocationLookup resolves a Bucket and Object Key against the authoritative File records.
// It must return an error for an absent File.
type LocationLookup func(context.Context, string, string) (File, error)

// Store implements repository.Store and serves local media requests. One Store
// instance must be shared by upload handlers and cleanup for a storage root.
type Store struct {
	root           string
	appURL         string
	key            []byte
	lookup         Lookup
	lookupLocation LocationLookup
	mu             sync.RWMutex
}

var _ repository.Store = (*Store)(nil)

// New creates a Store using a persistent, private signing key in root.
// Issued URLs stay origin-relative, matching the local development default.
func New(root string, lookup Lookup) (*Store, error) {
	return NewWithLookups(root, lookup, nil, "")
}

// NewWithAppURL creates a Store that prefixes issued URLs with appURL.
// An empty appURL keeps origin-relative URLs.
func NewWithAppURL(root string, lookup Lookup, appURL string) (*Store, error) {
	return NewWithLookups(root, lookup, nil, appURL)
}

// NewWithLookups creates a Store that can serve File ID URLs and path-based URLs.
func NewWithLookups(root string, lookup Lookup, lookupLocation LocationLookup, appURL string) (*Store, error) {
	if root == "" || lookup == nil {
		return nil, errors.New("storage root and file lookup are required")
	}
	normalized, err := normalizeAppURL(appURL)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "staging"), 0o700); err != nil {
		return nil, fmt.Errorf("create staging directory: %w", err)
	}
	key, err := loadKey(root)
	if err != nil {
		return nil, err
	}
	return &Store{root: root, appURL: normalized, key: key, lookup: lookup, lookupLocation: lookupLocation}, nil
}

func normalizeAppURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("APP_URL is invalid: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", errors.New("APP_URL must be an absolute http or https URL")
	}
	if parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("APP_URL must be an absolute http or https URL")
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(parsed.Path, "/"))
	if parsed.Path != "" && parsed.Path != "/" && cleaned != strings.TrimSuffix(parsed.Path, "/") {
		return "", errors.New("APP_URL path must not contain empty, current, or parent segments")
	}
	parsed.Path = strings.TrimSuffix(cleaned, "/")
	if parsed.Path == "/" {
		parsed.Path = ""
	}
	parsed.RawPath = ""
	return strings.TrimSuffix(parsed.String(), "/"), nil
}

func (s *Store) mediaURL(fileID, rawQuery string) string {
	return s.absoluteURL("/media/"+fileID, rawQuery)
}

func (s *Store) readURL(file repository.FileLocation, rawQuery string) string {
	return s.absoluteURL(mediaPath(file.Bucket, file.ObjectKey), rawQuery)
}

func (s *Store) absoluteURL(path, rawQuery string) string {
	u := path
	if rawQuery != "" {
		u += "?" + rawQuery
	}
	if s.appURL == "" {
		return u
	}
	return s.appURL + u
}

func mediaPath(bucket, objectKey string) string {
	parts := append([]string{bucket}, strings.Split(objectKey, "/")...)
	escaped := make([]string, len(parts))
	for i, part := range parts {
		escaped[i] = url.PathEscape(part)
	}
	return "/media/" + strings.Join(escaped, "/")
}

func loadKey(root string) ([]byte, error) {
	path := filepath.Join(root, ".capability-key")
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != 32 {
			return nil, errors.New("invalid storage signing key")
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read storage signing key: %w", err)
	}
	key = make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return nil, fmt.Errorf("generate storage signing key: %w", err)
	}
	tmp, err := os.CreateTemp(root, ".key-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary signing key: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err = tmp.Write(key); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("write signing key: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return nil, fmt.Errorf("close signing key: %w", err)
	}
	if err = os.Link(tmp.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return loadKey(root)
		}
		return nil, fmt.Errorf("publish signing key: %w", err)
	}
	return key, nil
}

func validLocation(file repository.FileLocation) bool {
	if _, err := uuid.Parse(file.FileID); err != nil || !validBucket(file.Bucket) || file.ObjectKey == "" || strings.Contains(file.ObjectKey, `\`) {
		return false
	}
	for _, part := range strings.Split(file.ObjectKey, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func validBucket(bucket string) bool {
	if strings.TrimSpace(bucket) == "" || strings.ContainsAny(bucket, `/\`) {
		return false
	}
	return bucket != "." && bucket != ".."
}

func (s *Store) hashedPath(file repository.FileLocation) (string, error) {
	if !validLocation(file) {
		return "", errors.New("invalid file location")
	}
	// Length-prefix the bucket so distinct bucket/key pairs cannot collide.
	sum := sha256.Sum256([]byte(strconv.Itoa(len(file.Bucket)) + ":" + file.Bucket + file.ObjectKey))
	return filepath.Join(s.root, "objects", hex.EncodeToString(sum[:])), nil
}

func (s *Store) stagingPath(file repository.FileLocation) (string, error) {
	if !validLocation(file) {
		return "", errors.New("invalid file location")
	}
	return filepath.Join(s.root, "staging", file.FileID), nil
}

func (s *Store) readablePath(file repository.FileLocation) (string, error) {
	if !validLocation(file) {
		return "", errors.New("invalid file location")
	}
	full := filepath.Join(s.root, file.Bucket, filepath.FromSlash(file.ObjectKey))
	rel, err := filepath.Rel(s.root, full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("invalid file location")
	}
	return full, nil
}

func (s *Store) existingPath(file repository.FileLocation) (string, error) {
	return s.findPath(file, false)
}

func (s *Store) migrationPath(file repository.FileLocation) (string, error) {
	return s.findPath(file, true)
}

func (s *Store) findPath(file repository.FileLocation, includeHashed bool) (string, error) {
	if !validLocation(file) {
		return "", errors.New("invalid file location")
	}
	candidates := make([]string, 0, 3)
	if path, err := s.readablePath(file); err == nil {
		candidates = append(candidates, path)
	}
	if path, err := s.stagingPath(file); err == nil {
		candidates = append(candidates, path)
	}
	if includeHashed {
		if path, err := s.hashedPath(file); err == nil {
			candidates = append(candidates, path)
		} else {
			return "", err
		}
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("stat object: %w", err)
		}
	}
	return "", repository.ErrObjectNotFound
}

func (s *Store) Open(ctx context.Context, file repository.FileLocation) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := s.existingPath(file)
	if errors.Is(err, repository.ErrObjectNotFound) {
		return nil, fmt.Errorf("open object: %w", repository.ErrObjectNotFound)
	}
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("open object: %w", repository.ErrObjectNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("open object: %w", err)
	}
	return f, nil
}

func (s *Store) Publish(ctx context.Context, staged, published repository.FileLocation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if staged.FileID != published.FileID {
		return errors.New("invalid file location")
	}
	src, err := s.stagingPath(staged)
	if err != nil {
		return err
	}
	if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
		// A retry after a previous publish may already have the readable object.
		if path, findErr := s.existingPath(published); findErr == nil && path != src {
			return nil
		}
		if hashed, hashErr := s.hashedPath(staged); hashErr == nil {
			if _, statErr := os.Stat(hashed); statErr == nil {
				src = hashed
			} else {
				return fmt.Errorf("publish object: %w", repository.ErrObjectNotFound)
			}
		} else {
			return hashErr
		}
	} else if err != nil {
		return fmt.Errorf("stat staged object: %w", err)
	}
	dst, err := s.readablePath(published)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return fmt.Errorf("create object directory: %w", err)
	}
	if err := os.Link(src, dst); err != nil {
		if errors.Is(err, os.ErrExist) {
			srcInfo, srcErr := os.Stat(src)
			dstInfo, dstErr := os.Stat(dst)
			if srcErr == nil && dstErr == nil && os.SameFile(srcInfo, dstInfo) {
				return nil
			}
			return errors.New("object already exists")
		}
		return fmt.Errorf("publish object: %w", err)
	}
	return nil
}

func (s *Store) Stage(ctx context.Context, file repository.FileLocation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dst, err := s.stagingPath(file)
	if err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat staged object: %w", err)
	}
	src, err := s.migrationPath(file)
	if errors.Is(err, repository.ErrObjectNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if src == dst {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Link(src, dst); err != nil {
		if errors.Is(err, os.ErrExist) {
			return nil
		}
		return fmt.Errorf("stage object: %w", err)
	}
	return nil
}

func (s *Store) DiscardHashedObjects(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Join(s.root, "objects")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list hashed objects: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("discard hashed object: %w", err)
		}
	}
	return nil
}

func (s *Store) Delete(ctx context.Context, file repository.FileLocation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validLocation(file) {
		return errors.New("invalid file location")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	paths := []string{}
	if path, err := s.readablePath(file); err == nil {
		paths = append(paths, path)
		// A rolled-back confirmation can leave the verified extension on disk
		// while metadata still has the reserved key without that extension.
		if filepath.Ext(path) == "" {
			matches, globErr := filepath.Glob(path + ".*")
			if globErr != nil {
				return fmt.Errorf("delete object: %w", globErr)
			}
			paths = append(paths, matches...)
		}
	}
	if path, err := s.stagingPath(file); err == nil {
		paths = append(paths, path)
	}
	if path, err := s.hashedPath(file); err == nil {
		paths = append(paths, path)
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("delete object: %w", err)
		}
	}
	return nil
}

func (s *Store) CreatePutURL(ctx context.Context, input repository.PutURLInput) (string, error) {
	if input.ByteLimit <= 0 || input.ByteLimit == int64(^uint64(0)>>1) {
		return "", errors.New("invalid byte limit")
	}
	return s.signedURL(ctx, input.File, "PUT", input.ExpiresAt, input.ByteLimit)
}

func (s *Store) CreateReadURL(ctx context.Context, input repository.ReadURLInput) (repository.ReadURL, error) {
	if input.Public {
		if err := ctx.Err(); err != nil {
			return repository.ReadURL{}, err
		}
		if !validLocation(input.File) {
			return repository.ReadURL{}, errors.New("invalid file location")
		}
		return repository.ReadURL{URL: s.readURL(input.File, "")}, nil
	}
	u, err := s.signedReadURL(ctx, input.File, input.ExpiresAt)
	if err != nil {
		return repository.ReadURL{}, err
	}
	expires := input.ExpiresAt
	return repository.ReadURL{URL: u, ExpiresAt: &expires}, nil
}

func (s *Store) signedReadURL(ctx context.Context, file repository.FileLocation, expires time.Time) (string, error) {
	q, err := s.signedQuery(ctx, file, "GET", expires, 0)
	if err != nil {
		return "", err
	}
	return s.readURL(file, q), nil
}

func (s *Store) signedURL(ctx context.Context, file repository.FileLocation, method string, expires time.Time, limit int64) (string, error) {
	q, err := s.signedQuery(ctx, file, method, expires, limit)
	if err != nil {
		return "", err
	}
	return s.mediaURL(file.FileID, q), nil
}

func (s *Store) signedQuery(ctx context.Context, file repository.FileLocation, method string, expires time.Time, limit int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !validLocation(file) || !expires.After(time.Now()) {
		return "", errors.New("invalid file location or expiration")
	}
	exp := strconv.FormatInt(expires.Unix(), 10)
	lim := strconv.FormatInt(limit, 10)
	q := url.Values{"expires": {exp}, "limit": {lim}, "signature": {s.sign(method, file, exp, lim)}}
	return q.Encode(), nil
}

func (s *Store) sign(method string, file repository.FileLocation, exp, limit string) string {
	mac := hmac.New(sha256.New, s.key)
	_, _ = io.WriteString(mac, method+"\n"+file.FileID+"\n"+strconv.Itoa(len(file.Bucket))+":"+file.Bucket+file.ObjectKey+"\n"+exp+"\n"+limit)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Store) authorized(r *http.Request, file repository.FileLocation) (int64, bool) {
	limit, ok := s.authorizedLocation(r, file)
	if ok {
		return limit, true
	}
	legacy, found := legacyLocation(file)
	if !found {
		return 0, false
	}
	return s.authorizedLocation(r, legacy)
}

func (s *Store) authorizedLocation(r *http.Request, file repository.FileLocation) (int64, bool) {
	q := r.URL.Query()
	exp, err := strconv.ParseInt(q.Get("expires"), 10, 64)
	if err != nil || time.Now().Unix() >= exp {
		return 0, false
	}
	limit, err := strconv.ParseInt(q.Get("limit"), 10, 64)
	if err != nil {
		return 0, false
	}
	expected := s.sign(r.Method, file, q.Get("expires"), q.Get("limit"))
	return limit, hmac.Equal([]byte(expected), []byte(q.Get("signature")))
}

// legacyLocation reconstructs the pre-migration bucket and object key so
// unexpired signed URLs issued against covers or track-audio keep working.
func legacyLocation(file repository.FileLocation) (repository.FileLocation, bool) {
	switch file.Bucket {
	case "public":
		file.Bucket = "covers"
	case "private":
		file.Bucket = "track-audio"
	default:
		return repository.FileLocation{}, false
	}
	file.ObjectKey = stripVerifiedExtension(file.ObjectKey)
	return file, true
}

func stripVerifiedExtension(objectKey string) string {
	for _, extension := range []string{".webp", ".png", ".mp3", ".wav", ".flac", ".ogg", ".m4a"} {
		if strings.HasSuffix(objectKey, extension) {
			return strings.TrimSuffix(objectKey, extension)
		}
	}
	return objectKey
}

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

func validObjectKey(objectKey string) bool {
	if objectKey == "" || strings.Contains(objectKey, `\`) {
		return false
	}
	for _, part := range strings.Split(objectKey, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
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
