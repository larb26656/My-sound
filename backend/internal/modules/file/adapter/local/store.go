// Package local stores file bytes in a persistent local directory.
package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/appurl"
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

// NewWithLookups creates a Store that can serve File ID URLs and path-based URLs.
func NewWithLookups(root string, lookup Lookup, lookupLocation LocationLookup, appURL string) (*Store, error) {
	if root == "" || lookup == nil {
		return nil, errors.New("storage root and file lookup are required")
	}
	normalized, err := appurl.Parse(appURL)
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
	if err := ctx.Err(); err != nil {
		return repository.ReadURL{}, err
	}
	if !validLocation(input.File) {
		return repository.ReadURL{}, errors.New("invalid file location")
	}
	file, err := s.lookup(ctx, input.File.FileID)
	if err != nil {
		return repository.ReadURL{}, err
	}
	if file.Public {
		return repository.ReadURL{URL: s.readURL(input.File, "")}, nil
	}
	u, err := s.signedReadURL(ctx, input.File, input.ExpiresAt)
	if err != nil {
		return repository.ReadURL{}, err
	}
	expires := input.ExpiresAt
	return repository.ReadURL{URL: u, ExpiresAt: &expires}, nil
}
