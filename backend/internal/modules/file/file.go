// Package file manages file metadata and local storage capabilities.
package file

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/fnv"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/larb26656/plot/backend/internal/platform/database"
)

type Bucket string

const (
	Public  Bucket = "public"
	Private Bucket = "private"
)
const DefaultByteLimit int64 = 50 << 20
const DefaultLifetime = 15 * time.Minute
const DefaultMaxLifetime = 24 * time.Hour

var ErrInvalidPolicy = errors.New("invalid file policy")
var ErrNotFound = errors.New("file not found")

type Config struct {
	Root        string
	ByteLimit   int64
	MaxLifetime time.Duration
	Now         func() time.Time
	Validators  map[string]Validator
}
type StartRequest struct {
	Bucket            Bucket
	Key               string
	OriginalName      string
	AllowedMediaTypes []string
	ValidatorID       string
	ByteLimit         int64
	Lifetime          time.Duration
}
type Upload struct {
	ID        string
	URL       string
	ExpiresAt time.Time
}
type Service struct {
	DB          *database.Pool
	Root        string
	ByteLimit   int64
	MaxLifetime time.Duration
	Now         func() time.Time
	validators  map[string]Validator
	locks       [256]sync.Mutex
}

func New(db *database.Pool, cfg Config) (*Service, error) {
	if db == nil || cfg.Root == "" {
		return nil, errors.New("file storage requires database and root")
	}
	if cfg.ByteLimit == 0 {
		cfg.ByteLimit = DefaultByteLimit
	}
	if cfg.MaxLifetime == 0 {
		cfg.MaxLifetime = DefaultMaxLifetime
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.ByteLimit < 1 || cfg.MaxLifetime < DefaultLifetime {
		return nil, ErrInvalidPolicy
	}
	if err := os.MkdirAll(cfg.Root, 0700); err != nil {
		return nil, err
	}
	validators := make(map[string]Validator, len(cfg.Validators))
	for id, validator := range cfg.Validators {
		if id == "" || validator == nil {
			return nil, ErrInvalidPolicy
		}
		validators[id] = validator
	}
	return &Service{DB: db, Root: cfg.Root, ByteLimit: cfg.ByteLimit, MaxLifetime: cfg.MaxLifetime, Now: cfg.Now, validators: validators}, nil
}
func randomID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
func validKey(key string) bool {
	if key == "" || !utf8.ValidString(key) || strings.ContainsAny(key, "\\\x00") || strings.HasPrefix(key, "/") {
		return false
	}
	for _, p := range strings.Split(key, "/") {
		if p == "" || p == "." || p == ".." {
			return false
		}
	}
	return true
}
func (s *Service) Start(ctx context.Context, req StartRequest) (Upload, error) {
	if (req.Bucket != Public && req.Bucket != Private) || !validKey(req.Key) || req.OriginalName == "" || len(req.AllowedMediaTypes) == 0 {
		return Upload{}, ErrInvalidPolicy
	}
	if req.ValidatorID != "" && s.validators[req.ValidatorID] == nil {
		return Upload{}, ErrInvalidPolicy
	}
	for _, t := range req.AllowedMediaTypes {
		parsed, params, err := mime.ParseMediaType(t)
		if err != nil || parsed == "" || len(params) > 0 || strings.Contains(parsed, "*") {
			return Upload{}, ErrInvalidPolicy
		}
	}
	limit := req.ByteLimit
	if limit == 0 {
		limit = s.ByteLimit
	}
	if limit < 1 || limit > s.ByteLimit {
		return Upload{}, ErrInvalidPolicy
	}
	lifetime := req.Lifetime
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime <= 0 || lifetime > s.MaxLifetime {
		return Upload{}, ErrInvalidPolicy
	}
	id, err := randomID()
	if err != nil {
		return Upload{}, err
	}
	token, err := randomID()
	if err != nil {
		return Upload{}, err
	}
	allowed, err := json.Marshal(req.AllowedMediaTypes)
	if err != nil {
		return Upload{}, err
	}
	now := s.Now()
	expires := now.Add(lifetime)
	err = s.DB.WithinTransaction(ctx, func(ctx context.Context) error {
		_, err := s.DB.ExecContext(ctx, `INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,validator_id,byte_limit,created_at,confirmation_deadline) VALUES(?,?,?,?,?,?,?,?,?)`, id, req.Bucket, req.Key, req.OriginalName, string(allowed), req.ValidatorID, limit, now.UnixNano(), now.Add(24*time.Hour).UnixNano())
		if err != nil {
			return err
		}
		_, err = s.DB.ExecContext(ctx, `INSERT INTO file_put_tokens(token,file_id,expires_at) VALUES(?,?,?)`, token, id, expires.UnixNano())
		return err
	})
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: id, URL: "/media/upload/" + id + "?token=" + token, ExpiresAt: expires}, nil
}
func (s *Service) fileLock(id string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return &s.locks[h.Sum32()%uint32(len(s.locks))]
}
func (s *Service) ObjectPath(id string) string { return filepath.Join(s.Root, id) }
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		s.serveRead(w, r)
		return
	}
	if r.Method != http.MethodPut || !strings.HasPrefix(r.URL.Path, "/media/upload/") {
		http.NotFound(w, r)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/media/upload/")
	lock := s.fileLock(id)
	lock.Lock()
	defer lock.Unlock()
	token := r.URL.Query().Get("token")
	var limit, expires int64
	var state string
	err := s.DB.QueryRowContext(r.Context(), `SELECT f.byte_limit,t.expires_at,f.state FROM files f JOIN file_put_tokens t ON t.file_id=f.id WHERE f.id=? AND t.token=?`, id, token).Scan(&limit, &expires, &state)
	if err != nil || state != "pending" || !s.Now().Before(time.Unix(0, expires)) {
		http.NotFound(w, r)
		return
	}
	if r.ContentLength > limit {
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return
	}
	path := s.ObjectPath(id)
	if _, err := os.Stat(path); err == nil {
		http.Error(w, "object already exists", http.StatusConflict)
		return
	} else if !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "storage error", 500)
		return
	}
	tmp, err := os.CreateTemp(s.Root, ".upload-")
	if err != nil {
		http.Error(w, "storage error", 500)
		return
	}
	defer os.Remove(tmp.Name())
	written, err := io.Copy(tmp, io.LimitReader(r.Body, limit+1))
	closeErr := tmp.Close()
	if err != nil || closeErr != nil || r.Context().Err() != nil {
		http.Error(w, "upload interrupted", 400)
		return
	}
	if written > limit {
		http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
		return
	}
	if r.ContentLength >= 0 && written != r.ContentLength {
		http.Error(w, "upload interrupted", 400)
		return
	}
	if err := os.Link(tmp.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			http.Error(w, "object already exists", 409)
		} else {
			http.Error(w, "storage error", 500)
		}
		return
	}
	w.WriteHeader(http.StatusCreated)
}

var _ http.Handler = (*Service)(nil)
