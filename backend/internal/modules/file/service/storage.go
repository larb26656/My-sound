package service

import (
	"io"
	"os"
)

// Storage isolates byte operations from file metadata and authorization.
type Storage interface {
	Open(id string) (StoredFile, error)
	Exists(id string) (bool, error)
	Create() (TemporaryObject, error)
	Remove(id string) error
}

type StoredFile interface {
	io.ReadSeeker
	io.Closer
	Stat() (os.FileInfo, error)
}

type TemporaryObject interface {
	io.Writer
	Close() error
	Publish(id string) error
	Discard() error
}
