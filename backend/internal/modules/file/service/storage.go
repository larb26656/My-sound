package service

import (
	"io"
	"time"
)

// Storage isolates file bytes and transfer target creation from file metadata.
type Storage interface {
	PresignPut(id string, expiresAt time.Time) (TransferTarget, error)
	PresignGet(id string, expiresAt time.Time) (TransferTarget, error)
	Inspect(id string) (ObjectInfo, error)
	Open(id string) (io.ReadCloser, error)
	Exists(id string) (bool, error)
	Remove(id string) error
}

type TransferTarget struct {
	URL       string
	ExpiresAt time.Time
}

type ObjectInfo struct {
	Size      int64
	IsRegular bool
}
