package localstorage

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	fileservice "github.com/larb26656/plot/backend/internal/modules/file/service"
)

// Storage stores file objects in a persistent local directory.
type Storage struct{ root string }

func New(root string) (*Storage, error) {
	if root == "" {
		return nil, errors.New("file storage requires root")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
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
				_ = f.Close()
				return nil, e
			}
		}
		_ = f.Close()
	}
	return &Storage{root: root}, nil
}

func (l *Storage) Open(id string) (fileservice.StoredFile, error) {
	return os.Open(filepath.Join(l.root, id))
}

func (l *Storage) Exists(id string) (bool, error) {
	_, err := os.Stat(filepath.Join(l.root, id))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (l *Storage) Remove(id string) error { return os.Remove(filepath.Join(l.root, id)) }

func (l *Storage) Create() (fileservice.TemporaryObject, error) {
	f, err := os.CreateTemp(l.root, ".upload-")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return nil, err
	}
	return &temporaryObject{f: f, root: l.root}, nil
}

type temporaryObject struct {
	f    *os.File
	root string
}

func (t *temporaryObject) Write(p []byte) (int, error) { return t.f.Write(p) }
func (t *temporaryObject) Close() error                { return t.f.Sync() }
func (t *temporaryObject) Publish(id string) error {
	return os.Link(t.f.Name(), filepath.Join(t.root, id))
}

func (t *temporaryObject) Discard() error {
	err := os.Remove(t.f.Name())
	_ = syscall.Flock(int(t.f.Fd()), syscall.LOCK_UN)
	closeErr := t.f.Close()
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	return errors.Join(err, closeErr)
}

var (
	_ fileservice.Storage = (*Storage)(nil)
	_ io.Writer           = (*temporaryObject)(nil)
)
