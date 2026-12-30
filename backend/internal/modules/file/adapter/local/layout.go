package local

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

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
	return s.findCurrentPath(file)
}

func (s *Store) migrationPath(file repository.FileLocation) (string, error) {
	return s.findMigrationPath(file)
}

func (s *Store) findCurrentPath(file repository.FileLocation) (string, error) {
	readable, err := s.readablePath(file)
	if err != nil {
		return "", err
	}
	staged, err := s.stagingPath(file)
	if err != nil {
		return "", err
	}
	return firstExistingPath(readable, staged)
}

func (s *Store) findMigrationPath(file repository.FileLocation) (string, error) {
	readable, err := s.readablePath(file)
	if err != nil {
		return "", err
	}
	staged, err := s.stagingPath(file)
	if err != nil {
		return "", err
	}
	hashed, err := s.hashedPath(file)
	if err != nil {
		return "", err
	}
	return firstExistingPath(readable, staged, hashed)
}

func firstExistingPath(candidates ...string) (string, error) {
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("stat object: %w", err)
		}
	}
	return "", repository.ErrObjectNotFound
}
