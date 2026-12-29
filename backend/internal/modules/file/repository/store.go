package repository

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrObjectNotFound identifies an object that has not been stored or no longer exists.
var ErrObjectNotFound = errors.New("file object not found")

// Store provides access to file bytes and storage-issued URLs. File state and
// bucket access policy are owned by the File service, not by this interface.
type Store interface {
	// CreatePutURL grants a time-limited, create-only upload. The adapter must
	// enforce ByteLimit on received bytes and prevent overwrites, including
	// concurrent uploads. An interrupted upload must be retryable.
	CreatePutURL(ctx context.Context, input PutURLInput) (string, error)

	// CreateGetURL grants a time-limited read of a private file.
	CreateGetURL(ctx context.Context, input GetURLInput) (string, error)

	// PublicURL returns the stable read URL for a file in a public bucket.
	PublicURL(ctx context.Context, file FileLocation) (string, error)

	// Open opens the stored bytes for verification. The caller must close the
	// returned stream. An absent object returns an error wrapping ErrObjectNotFound.
	Open(ctx context.Context, file FileLocation) (io.ReadCloser, error)

	// Delete removes stored bytes. Deleting an absent object succeeds. The caller
	// must coordinate cleanup with URL expiry and active uploads.
	Delete(ctx context.Context, file FileLocation) error
}

// FileLocation identifies a File and its reserved storage location.
type FileLocation struct {
	FileID    string
	Bucket    string
	ObjectKey string
}

// PutURLInput specifies the upload location, expiration, and byte limit.
type PutURLInput struct {
	File      FileLocation
	ExpiresAt time.Time
	ByteLimit int64
}

// GetURLInput specifies the read location and expiration.
type GetURLInput struct {
	File      FileLocation
	ExpiresAt time.Time
}
