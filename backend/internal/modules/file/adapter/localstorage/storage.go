package localstorage

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
	fileservice "github.com/larb26656/plot/backend/internal/modules/file/service"
)

const (
	capabilityKeyFile = ".capability-key"
	capabilityVersion = "v1"
)

// Storage stores file objects and issues local HTTP capabilities for transfers.
type Storage struct {
	root   string
	secret []byte
}

func New(root string) (*Storage, error) {
	if root == "" {
		return nil, errors.New("file storage requires root")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	secret, err := loadCapabilitySecret(root)
	if err != nil {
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
	return &Storage{root: root, secret: secret}, nil
}

func loadCapabilitySecret(root string) ([]byte, error) {
	path := filepath.Join(root, capabilityKeyFile)
	secret, err := os.ReadFile(path)
	if err == nil {
		if len(secret) != sha256.Size {
			return nil, fmt.Errorf("invalid local file capability key length")
		}
		return secret, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	secret = make([]byte, sha256.Size)
	if _, err := rand.Read(secret); err != nil {
		return nil, fmt.Errorf("generate local file capability key: %w", err)
	}
	tmp, err := os.CreateTemp(root, ".capability-key-")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if _, err := tmp.Write(secret); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	if err := os.Link(tmpPath, path); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		secret, err = os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if len(secret) != sha256.Size {
			return nil, errors.New("invalid local file capability key length")
		}
	}
	return secret, nil
}

func (s *Storage) PresignPut(id string, expiresAt time.Time) (fileservice.TransferTarget, error) {
	return s.presign("PUT", "/media/upload/"+id, id, expiresAt)
}

func (s *Storage) PresignGet(id string, expiresAt time.Time) (fileservice.TransferTarget, error) {
	return s.presign("GET", "/media/private/"+id, id, expiresAt)
}

func (s *Storage) presign(method, path, id string, expiresAt time.Time) (fileservice.TransferTarget, error) {
	if id == "" || expiresAt.IsZero() {
		return fileservice.TransferTarget{}, errors.New("invalid local file capability")
	}
	token := s.sign(method, id, expiresAt.UnixNano())
	return fileservice.TransferTarget{URL: path + "?token=" + token, ExpiresAt: expiresAt}, nil
}

func (s *Storage) sign(method, id string, expires int64) string {
	payload := capabilityVersion + "\n" + method + "\n" + id + "\n" + strconv.FormatInt(expires, 10)
	encoded := base64.RawURLEncoding.EncodeToString([]byte(payload))
	mac := hmac.New(sha256.New, s.secret)
	_, _ = io.WriteString(mac, payload)
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Storage) verify(token, method, id string, now time.Time) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	fields := strings.Split(string(payload), "\n")
	if len(fields) != 4 || fields[0] != capabilityVersion || fields[1] != method || fields[2] != id {
		return false
	}
	expires, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil || !now.Before(time.Unix(0, expires)) {
		return false
	}
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write(payload)
	return hmac.Equal(signature, mac.Sum(nil))
}

func (s *Storage) Inspect(id string) (fileservice.ObjectInfo, error) {
	info, err := os.Stat(filepath.Join(s.root, id))
	if err != nil {
		return fileservice.ObjectInfo{}, err
	}
	return fileservice.ObjectInfo{Size: info.Size(), IsRegular: info.Mode().IsRegular()}, nil
}

func (s *Storage) Open(id string) (io.ReadCloser, error) {
	return os.Open(filepath.Join(s.root, id))
}

func (s *Storage) Exists(id string) (bool, error) {
	_, err := os.Stat(filepath.Join(s.root, id))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func (s *Storage) Remove(id string) error { return os.Remove(filepath.Join(s.root, id)) }

func (s *Storage) createTemporary() (*temporaryObject, error) {
	f, err := os.CreateTemp(s.root, ".upload-")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return nil, err
	}
	return &temporaryObject{f: f, root: s.root}, nil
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

// FileAccess lets the local HTTP adapter ask the file service to enforce
// metadata policy and perform storage operations after capability validation.
type FileAccess interface {
	BeginUpload(context.Context, string) (int64, func(), error)
	ReadAccess(context.Context, string, fileapi.Bucket) (string, error)
}

func (s *Storage) Handler(access FileAccess, now func() time.Time) http.Handler {
	if now == nil {
		now = time.Now
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case strings.HasPrefix(path, "/media/upload/") && r.Method == http.MethodPut:
			id := strings.TrimPrefix(path, "/media/upload/")
			if !s.verify(r.URL.Query().Get("token"), "PUT", id, now()) {
				http.NotFound(w, r)
				return
			}
			maxBytes, release, err := access.BeginUpload(r.Context(), id)
			if err != nil {
				writeUploadError(w, r, err)
				return
			}
			defer release()
			if r.ContentLength > maxBytes {
				http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
				return
			}
			tmp, err := s.createTemporary()
			if err != nil {
				http.Error(w, "storage error", http.StatusInternalServerError)
				return
			}
			defer func() { _ = tmp.Discard() }()
			written, err := io.Copy(tmp, io.LimitReader(r.Body, maxBytes+1))
			closeErr := tmp.Close()
			if err != nil || closeErr != nil || r.Context().Err() != nil {
				http.Error(w, "upload interrupted", http.StatusBadRequest)
				return
			}
			if written > maxBytes {
				http.Error(w, "file too large", http.StatusRequestEntityTooLarge)
				return
			}
			if r.ContentLength >= 0 && written != r.ContentLength {
				http.Error(w, "upload interrupted", http.StatusBadRequest)
				return
			}
			if err := tmp.Publish(id); errors.Is(err, os.ErrExist) {
				http.Error(w, "object already exists", http.StatusConflict)
				return
			} else if err != nil {
				http.Error(w, "storage error", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
		case strings.HasPrefix(path, "/media/public/") && (r.Method == http.MethodGet || r.Method == http.MethodHead):
			id := strings.TrimPrefix(path, "/media/public/")
			s.serveRead(w, r, access, id, fileapi.Public, false)
		case strings.HasPrefix(path, "/media/private/") && (r.Method == http.MethodGet || r.Method == http.MethodHead):
			id := strings.TrimPrefix(path, "/media/private/")
			if !s.verify(r.URL.Query().Get("token"), "GET", id, now()) {
				http.NotFound(w, r)
				return
			}
			s.serveRead(w, r, access, id, fileapi.Private, true)
		default:
			http.NotFound(w, r)
		}
	})
}

func (s *Storage) serveRead(w http.ResponseWriter, r *http.Request, access FileAccess, id string, bucket fileapi.Bucket, private bool) {
	mediaType, err := access.ReadAccess(r.Context(), id, bucket)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(s.root, id))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", mediaType)
	if private {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	http.ServeContent(w, r, "", time.Time{}, f)
}

func writeUploadError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, fileservice.ErrNotFound), errors.Is(err, fileservice.ErrUploadIneligible):
		http.NotFound(w, r)
	case errors.Is(err, fileservice.ErrObjectExists):
		http.Error(w, "object already exists", http.StatusConflict)
	default:
		http.Error(w, "storage error", http.StatusInternalServerError)
	}
}

var (
	_ fileservice.Storage = (*Storage)(nil)
	_ io.Writer           = (*temporaryObject)(nil)
)
