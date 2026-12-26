package file

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Storage isolates byte operations from metadata and authorization decisions.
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

// LocalStorage stores objects in a persistent local directory.
type LocalStorage struct{ root string }

func NewLocalStorage(root string) (*LocalStorage, error) {
	if root == "" {
		return nil, errors.New("file storage requires root")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".upload-") || entry.IsDir() {
			continue
		}
		path := filepath.Join(root, entry.Name())
		f, e := os.OpenFile(path, os.O_RDWR, 0)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return nil, e
		}
		if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
			e = os.Remove(path)
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
			if e != nil && !errors.Is(e, os.ErrNotExist) {
				f.Close()
				return nil, e
			}
		}
		f.Close()
	}
	return &LocalStorage{root: root}, nil
}
func (l *LocalStorage) Open(id string) (StoredFile, error) { return os.Open(filepath.Join(l.root, id)) }
func (l *LocalStorage) Exists(id string) (bool, error) {
	_, err := os.Stat(filepath.Join(l.root, id))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
func (l *LocalStorage) Remove(id string) error { return os.Remove(filepath.Join(l.root, id)) }
func (l *LocalStorage) Create() (TemporaryObject, error) {
	f, err := os.CreateTemp(l.root, ".upload-")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	return &localTemporary{f: f, root: l.root}, nil
}

type localTemporary struct {
	f    *os.File
	root string
}

func (t *localTemporary) Write(p []byte) (int, error) { return t.f.Write(p) }
func (t *localTemporary) Close() error                { return t.f.Sync() }
func (t *localTemporary) Publish(id string) error {
	return os.Link(t.f.Name(), filepath.Join(t.root, id))
}
func (t *localTemporary) Discard() error {
	err := os.Remove(t.f.Name())
	_ = syscall.Flock(int(t.f.Fd()), syscall.LOCK_UN)
	closeErr := t.f.Close()
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return errors.Join(err, closeErr)
}
