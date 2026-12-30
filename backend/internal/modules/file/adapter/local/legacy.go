package local

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

func (s *Store) hashedPath(file repository.FileLocation) (string, error) {
	if !validLocation(file) {
		return "", errors.New("invalid file location")
	}
	// Length-prefix the bucket so distinct bucket/key pairs cannot collide.
	sum := sha256.Sum256([]byte(strconv.Itoa(len(file.Bucket)) + ":" + file.Bucket + file.ObjectKey))
	return filepath.Join(s.root, "objects", hex.EncodeToString(sum[:])), nil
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
