// Package service coordinates file lifecycle operations, persistence, and storage.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"hash/fnv"
	"sync"
	"time"

	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
	"github.com/larb26656/plot/backend/internal/modules/file/domain"
	"github.com/larb26656/plot/backend/internal/modules/file/repository"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

type Bucket = fileapi.Bucket

const (
	Public  = fileapi.Public
	Private = fileapi.Private
)

const (
	DefaultByteLimit   int64 = 50 << 20
	DefaultLifetime          = 15 * time.Minute
	DefaultMaxLifetime       = 24 * time.Hour
)

var (
	ErrInvalidPolicy    = domain.ErrInvalidPolicy
	ErrNotFound         = domain.ErrNotFound
	ErrUploadIneligible = domain.ErrUploadIneligible
	ErrObjectExists     = domain.ErrObjectExists
)

type Rejection = domain.Rejection

type Config struct {
	ByteLimit   int64
	MaxLifetime time.Duration
	Now         func() time.Time
	Validators  map[string]Validator
}
type (
	StartRequest = fileapi.StartRequest
	Upload       = fileapi.Upload
	Service      struct {
		db          *database.Pool
		byteLimit   int64
		maxLifetime time.Duration
		now         func() time.Time
		validators  map[string]Validator
		storage     Storage
		repo        repository.Repository
		proof       *byte
		locks       [256]sync.Mutex
	}
)

func New(db *database.Pool, repo repository.Repository, storage Storage, cfg Config) (*Service, error) {
	if db == nil || repo == nil || storage == nil {
		return nil, errors.New("file service requires database, repository, and storage")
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
	validators := make(map[string]Validator, len(cfg.Validators))
	for id, validator := range cfg.Validators {
		if id == "" || validator == nil {
			return nil, ErrInvalidPolicy
		}
		validators[id] = validator
	}
	return &Service{db: db, byteLimit: cfg.ByteLimit, maxLifetime: cfg.MaxLifetime, now: cfg.Now, validators: validators, storage: storage, repo: repo, proof: new(byte)}, nil
}

func randomID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (s *Service) Start(ctx context.Context, req StartRequest) (Upload, error) {
	if err := domain.ValidateUploadPolicy(domain.Bucket(req.Bucket), req.Key, req.OriginalName, req.AllowedMediaTypes); err != nil {
		return Upload{}, ErrInvalidPolicy
	}
	if req.ValidatorID != "" && s.validators[req.ValidatorID] == nil {
		return Upload{}, ErrInvalidPolicy
	}
	limit := req.ByteLimit
	if limit == 0 {
		limit = s.byteLimit
	}
	if limit < 1 || limit > s.byteLimit {
		return Upload{}, ErrInvalidPolicy
	}
	lifetime := req.Lifetime
	if lifetime == 0 {
		lifetime = DefaultLifetime
	}
	if lifetime <= 0 || lifetime > s.maxLifetime {
		return Upload{}, ErrInvalidPolicy
	}
	id, err := randomID()
	if err != nil {
		return Upload{}, err
	}
	allowed, err := json.Marshal(req.AllowedMediaTypes)
	if err != nil {
		return Upload{}, err
	}
	now := s.now()
	expires := now.Add(lifetime)
	target, err := s.storage.PresignPut(id, expires)
	if err != nil {
		return Upload{}, err
	}
	err = s.repo.Create(ctx, repository.Record{ID: id, Bucket: domain.Bucket(req.Bucket), Key: req.Key, OriginalName: req.OriginalName, Allowed: string(allowed), Validator: req.ValidatorID, Limit: limit, Created: now.UnixNano(), Deadline: now.Add(24 * time.Hour).UnixNano()})
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: id, URL: target.URL, ExpiresAt: target.ExpiresAt}, nil
}

func (s *Service) fileLock(id string) *sync.Mutex {
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return &s.locks[h.Sum32()%uint32(len(s.locks))]
}

var _ fileapi.Provider = (*Service)(nil)
