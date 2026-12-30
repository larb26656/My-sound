package repository

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrObjectNotFound identifies an object that has not been stored or no longer exists.
var ErrObjectNotFound = errors.New("file object not found")

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_store.go -package=mocks . Store

// Store provides access to file bytes and storage-issued URLs. File state
// remains owned by the File service. CreateReadURL uses Bucket policy to
// return an unsigned URL or an expiring private URL.
type Store interface {
	// CreatePutURL grants a time-limited, create-only upload. The adapter must
	// enforce ByteLimit on received bytes and prevent overwrites, including
	// concurrent uploads. An interrupted upload must be retryable.
	CreatePutURL(ctx context.Context, input PutURLInput) (string, error)

	// CreateReadURL returns a read URL for the file. The adapter uses Bucket
	// policy to return an unsigned URL or an expiring URL bound to GET.
	CreateReadURL(ctx context.Context, input ReadURLInput) (ReadURL, error)

	// Open opens the stored bytes for verification. The caller must close the
	// returned stream. An absent object returns an error wrapping ErrObjectNotFound.
	Open(ctx context.Context, file FileLocation) (io.ReadCloser, error)

	// Publish copies verified staged bytes to the readable object path. Publishing
	// the same File again succeeds. A different object at the destination fails.
	Publish(ctx context.Context, staged, published FileLocation) error

	// Stage copies existing bytes into the File ID staging area so a later
	// metadata change can still open them. Staging an already staged or absent
	// object succeeds.
	Stage(ctx context.Context, file FileLocation) error

	// Delete removes stored bytes. Deleting an absent object succeeds. The caller
	// must coordinate cleanup with URL expiry and active uploads.
	Delete(ctx context.Context, file FileLocation) error

	// DiscardHashedObjects removes leftover hashed objects after every File has
	// moved to the readable layout. Callers must not invoke this while a File
	// still depends on a hashed object.
	DiscardHashedObjects(ctx context.Context) error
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

// ReadURLInput specifies the read location and expiration. The adapter uses
// Bucket policy to decide whether ExpiresAt applies.
type ReadURLInput struct {
	File      FileLocation
	ExpiresAt time.Time
}

// ReadURL is a storage-issued read URL. ExpiresAt is set only for private files.
type ReadURL struct {
	URL       string
	ExpiresAt *time.Time
}
