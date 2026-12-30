package local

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
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
)

func loadKey(root string) ([]byte, error) {
	path := filepath.Join(root, ".capability-key")
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != 32 {
			return nil, errors.New("invalid storage signing key")
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read storage signing key: %w", err)
	}
	key = make([]byte, 32)
	if _, err = rand.Read(key); err != nil {
		return nil, fmt.Errorf("generate storage signing key: %w", err)
	}
	tmp, err := os.CreateTemp(root, ".key-*")
	if err != nil {
		return nil, fmt.Errorf("create temporary signing key: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err = tmp.Write(key); err != nil {
		_ = tmp.Close()
		return nil, fmt.Errorf("write signing key: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return nil, fmt.Errorf("close signing key: %w", err)
	}
	if err = os.Link(tmp.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return loadKey(root)
		}
		return nil, fmt.Errorf("publish signing key: %w", err)
	}
	return key, nil
}

func (s *Store) signedReadURL(ctx context.Context, file repository.FileLocation, expires time.Time) (string, error) {
	q, err := s.signedQuery(ctx, file, "GET", expires, 0)
	if err != nil {
		return "", err
	}
	return s.readURL(file, q), nil
}

func (s *Store) signedURL(ctx context.Context, file repository.FileLocation, method string, expires time.Time, limit int64) (string, error) {
	q, err := s.signedQuery(ctx, file, method, expires, limit)
	if err != nil {
		return "", err
	}
	return s.mediaURL(file.FileID, q), nil
}

func (s *Store) signedQuery(ctx context.Context, file repository.FileLocation, method string, expires time.Time, limit int64) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if !validLocation(file) || !expires.After(time.Now()) {
		return "", errors.New("invalid file location or expiration")
	}
	exp := strconv.FormatInt(expires.Unix(), 10)
	lim := strconv.FormatInt(limit, 10)
	q := url.Values{"expires": {exp}, "limit": {lim}, "signature": {s.sign(method, file, exp, lim)}}
	return q.Encode(), nil
}

func (s *Store) sign(method string, file repository.FileLocation, exp, limit string) string {
	mac := hmac.New(sha256.New, s.key)
	_, _ = io.WriteString(mac, method+"\n"+file.FileID+"\n"+strconv.Itoa(len(file.Bucket))+":"+file.Bucket+file.ObjectKey+"\n"+exp+"\n"+limit)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *Store) authorized(r *http.Request, file repository.FileLocation) (int64, bool) {
	limit, ok := s.authorizedLocation(r, file)
	if ok {
		return limit, true
	}
	legacy, found := legacyLocation(file)
	if !found {
		return 0, false
	}
	return s.authorizedLocation(r, legacy)
}

func (s *Store) authorizedLocation(r *http.Request, file repository.FileLocation) (int64, bool) {
	q := r.URL.Query()
	exp, err := strconv.ParseInt(q.Get("expires"), 10, 64)
	if err != nil || time.Now().Unix() >= exp {
		return 0, false
	}
	limit, err := strconv.ParseInt(q.Get("limit"), 10, 64)
	if err != nil {
		return 0, false
	}
	expected := s.sign(r.Method, file, q.Get("expires"), q.Get("limit"))
	return limit, hmac.Equal([]byte(expected), []byte(q.Get("signature")))
}
