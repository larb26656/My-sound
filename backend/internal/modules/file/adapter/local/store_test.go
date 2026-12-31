package local

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/file/model"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/stretchr/testify/require"
)

func fixture(t *testing.T) (*Store, *File, string) {
	t.Helper()
	root := t.TempDir()
	file := &File{Location: repository.FileLocation{FileID: uuid.NewString(), Bucket: "public", ObjectKey: "music/เพลง.mp3"}, State: model.Pending, ByteLimit: 8, MediaType: "audio/mpeg", Public: true}
	store, err := NewWithLookups(root, lookupFile(file), lookupLocation(file), "")
	require.NoError(t, err)
	return store, file, root
}

func lookupFile(file *File) Lookup {
	return func(_ context.Context, id string) (File, error) {
		if id != file.Location.FileID {
			return File{}, errors.New("not found")
		}
		return *file, nil
	}
}

func lookupLocation(file *File) LocationLookup {
	return func(_ context.Context, bucket, objectKey string) (File, error) {
		if bucket != file.Location.Bucket || objectKey != file.Location.ObjectKey {
			return File{}, errors.New("not found")
		}
		return *file, nil
	}
}

func putURL(t *testing.T, s *Store, file *File) string {
	t.Helper()
	u, err := s.CreatePutURL(context.Background(), repository.PutURLInput{File: file.Location, ExpiresAt: time.Now().Add(time.Hour), ByteLimit: file.ByteLimit})
	require.NoError(t, err)
	return u
}

func request(s *Store, method, u string, body io.Reader) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(method, u, body))
	return w
}

func TestUpload(t *testing.T) {
	t.Run("enforces limits and permits retry without overwriting", func(t *testing.T) {
		s, file, _ := fixture(t)
		u := putURL(t, s, file)
		req := httptest.NewRequest(http.MethodPut, u, strings.NewReader("123456789"))
		req.ContentLength = -1
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		require.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
		require.Equal(t, http.StatusCreated, request(s, http.MethodPut, u, strings.NewReader("audio")).Code)
		require.Equal(t, http.StatusConflict, request(s, http.MethodPut, u, strings.NewReader("other")).Code)
		f, err := s.Open(context.Background(), file.Location)
		require.NoError(t, err)
		defer func() { _ = f.Close() }()
		data, err := io.ReadAll(f)
		require.NoError(t, err)
		require.Equal(t, "audio", string(data))
	})
	t.Run("concurrent uploads create one object", func(t *testing.T) {
		s, file, _ := fixture(t)
		u := putURL(t, s, file)
		codes := make(chan int, 2)
		var wg sync.WaitGroup
		for range 2 {
			wg.Add(1)
			go func() { defer wg.Done(); codes <- request(s, http.MethodPut, u, strings.NewReader("audio")).Code }()
		}
		wg.Wait()
		close(codes)
		got := []int{}
		for code := range codes {
			got = append(got, code)
		}
		require.ElementsMatch(t, []int{http.StatusCreated, http.StatusConflict}, got)
	})
	t.Run("interrupted writes leave object absent and allow retry", func(t *testing.T) {
		s, file, _ := fixture(t)
		u := putURL(t, s, file)
		req := httptest.NewRequest(http.MethodPut, u, strings.NewReader("short"))
		req.ContentLength = 8
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
		_, err := s.Open(context.Background(), file.Location)
		require.ErrorIs(t, err, repository.ErrObjectNotFound)
		require.Equal(t, http.StatusCreated, request(s, http.MethodPut, u, strings.NewReader("audio")).Code)
	})
}

func TestCreateReadURL(t *testing.T) {
	t.Run("should return an unsigned public URL from Bucket policy", func(t *testing.T) {
		// Arrange
		s, file, _ := fixture(t)
		expires := time.Now().Add(time.Hour)

		// Act
		read, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location, ExpiresAt: expires})

		// Assert
		require.NoError(t, err)
		require.Equal(t, "/media/public/music/"+url.PathEscape("เพลง.mp3"), read.URL)
		require.Nil(t, read.ExpiresAt)
	})
	t.Run("should return an expiring private URL from Bucket policy", func(t *testing.T) {
		// Arrange
		s, file, _ := fixture(t)
		file.Public = false
		file.Location.Bucket = "private"
		expires := time.Now().Add(time.Hour).UTC().Truncate(time.Second)

		// Act
		read, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location, ExpiresAt: expires})

		// Assert
		require.NoError(t, err)
		require.NotNil(t, read.ExpiresAt)
		require.True(t, expires.Equal(*read.ExpiresAt))
		parsed, err := url.Parse(read.URL)
		require.NoError(t, err)
		require.Equal(t, "/media/private/music/เพลง.mp3", parsed.Path)
		require.Equal(t, strconv.FormatInt(expires.Unix(), 10), parsed.Query().Get("expires"))
		require.NotEmpty(t, parsed.Query().Get("signature"))
	})
}

func TestRead(t *testing.T) {
	s, file, root := fixture(t)
	u := putURL(t, s, file)
	require.Equal(t, http.StatusCreated, request(s, http.MethodPut, u, strings.NewReader("audio")).Code)
	public, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location})
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, request(s, http.MethodGet, public.URL, nil).Code)
	file.State = model.Ready
	req := httptest.NewRequest(http.MethodGet, public.URL, nil)
	req.Header.Set("Range", "bytes=1-3")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, req)
	require.Equal(t, http.StatusPartialContent, w.Code)
	require.Equal(t, "udi", w.Body.String())
	require.Equal(t, "audio/mpeg", w.Header().Get("Content-Type"))
	require.Equal(t, "audio", request(s, http.MethodGet, "/media/"+file.Location.FileID, nil).Body.String())
	file.Public = false
	require.Equal(t, http.StatusForbidden, request(s, http.MethodGet, public.URL, nil).Code)
	private, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location, ExpiresAt: time.Now().Add(time.Hour)})
	require.NoError(t, err)
	reopened, err := NewWithLookups(root, s.lookup, s.lookupLocation, "")
	require.NoError(t, err)
	require.Equal(t, "audio", request(reopened, http.MethodGet, private.URL, nil).Body.String())
	require.Equal(t, http.StatusForbidden, request(reopened, http.MethodPut, private.URL, bytes.NewBufferString("x")).Code)
	require.Equal(t, http.StatusForbidden, request(s, http.MethodGet, "/media/"+file.Location.FileID, nil).Code)
	require.Equal(t, "audio", request(s, http.MethodGet, "/media/"+file.Location.FileID+"?"+mustQuery(t, private.URL), nil).Body.String())
	require.NoError(t, s.Delete(context.Background(), file.Location))
	require.NoError(t, s.Delete(context.Background(), file.Location))
	_, err = s.Open(context.Background(), file.Location)
	require.ErrorIs(t, err, repository.ErrObjectNotFound)
}

func mustQuery(t *testing.T, rawURL string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)
	return parsed.RawQuery
}

func TestAppURL(t *testing.T) {
	t.Run("keeps read URLs origin-relative when APP_URL is empty", func(t *testing.T) {
		s, file, _ := fixture(t)
		public, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location})
		require.NoError(t, err)
		require.Equal(t, "/media/public/music/"+url.PathEscape("เพลง.mp3"), public.URL)
		put, err := s.CreatePutURL(context.Background(), repository.PutURLInput{File: file.Location, ExpiresAt: time.Now().Add(time.Hour), ByteLimit: file.ByteLimit})
		require.NoError(t, err)
		require.True(t, strings.HasPrefix(put, "/media/"+file.Location.FileID+"?"))
	})
	t.Run("joins a configured origin and base path", func(t *testing.T) {
		root := t.TempDir()
		file := &File{Location: repository.FileLocation{FileID: uuid.NewString(), Bucket: "public", ObjectKey: "music/เพลง.mp3"}, State: model.Ready, ByteLimit: 8, MediaType: "audio/mpeg", Public: true}
		store, err := NewWithLookups(root, lookupFile(file), lookupLocation(file), "https://music.example.com/sound")
		require.NoError(t, err)

		public, err := store.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location})
		require.NoError(t, err)
		require.Equal(t, "https://music.example.com/sound/media/public/music/"+url.PathEscape("เพลง.mp3"), public.URL)

		put, err := store.CreatePutURL(context.Background(), repository.PutURLInput{File: file.Location, ExpiresAt: time.Now().Add(time.Hour), ByteLimit: file.ByteLimit})
		require.NoError(t, err)
		parsed, err := url.Parse(put)
		require.NoError(t, err)
		require.Equal(t, "https", parsed.Scheme)
		require.Equal(t, "music.example.com", parsed.Host)
		require.Equal(t, "/sound/media/"+file.Location.FileID, parsed.Path)
		require.NotEmpty(t, parsed.Query().Get("signature"))
	})
	t.Run("rejects an invalid APP_URL", func(t *testing.T) {
		_, err := NewWithLookups(t.TempDir(), func(context.Context, string) (File, error) {
			return File{}, errors.New("not found")
		}, nil, "https://music.example.com/sound?x=1")
		require.Error(t, err)
	})
}

func TestReadableLayout(t *testing.T) {
	t.Run("keeps interrupted uploads out of the published hierarchy", func(t *testing.T) {
		s, file, root := fixture(t)
		u := putURL(t, s, file)
		req := httptest.NewRequest(http.MethodPut, u, strings.NewReader("short"))
		req.ContentLength = 8
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
		_, err := os.Stat(filepath.Join(root, "staging", file.Location.FileID))
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = os.Stat(filepath.Join(root, file.Location.Bucket, "music", "เพลง.mp3"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})
	t.Run("rejects unsafe buckets and colliding publishes", func(t *testing.T) {
		s, file, root := fixture(t)
		u := putURL(t, s, file)
		require.Equal(t, http.StatusCreated, request(s, http.MethodPut, u, strings.NewReader("audio")).Code)
		unsafe := file.Location
		unsafe.Bucket = "../escape"
		_, err := s.CreatePutURL(context.Background(), repository.PutURLInput{File: unsafe, ExpiresAt: time.Now().Add(time.Hour), ByteLimit: file.ByteLimit})
		require.Error(t, err)
		published := file.Location
		published.ObjectKey = "music/published.mp3"
		require.NoError(t, os.MkdirAll(filepath.Join(root, "public", "music"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(root, "public", "music", "published.mp3"), []byte("other"), 0o600))
		err = s.Publish(context.Background(), file.Location, published)
		require.Error(t, err)
	})
	t.Run("stages a previously stored hashed object", func(t *testing.T) {
		s, file, root := fixture(t)
		sum := sha256.Sum256([]byte(strconv.Itoa(len(file.Location.Bucket)) + ":" + file.Location.Bucket + file.Location.ObjectKey))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "objects"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(root, "objects", hex.EncodeToString(sum[:])), []byte("legacy"), 0o600))
		require.NoError(t, s.Stage(context.Background(), file.Location))
		got, err := os.ReadFile(filepath.Join(root, "staging", file.Location.FileID))
		require.NoError(t, err)
		require.Equal(t, "legacy", string(got))
		require.NoError(t, s.Stage(context.Background(), file.Location))
	})
	t.Run("reads a current file from the readable layout", func(t *testing.T) {
		s, file, root := fixture(t)
		u := putURL(t, s, file)
		require.Equal(t, http.StatusCreated, request(s, http.MethodPut, u, strings.NewReader("audio")).Code)
		published := file.Location
		published.ObjectKey = "music/published.mp3"
		require.NoError(t, s.Publish(context.Background(), file.Location, published))
		file.Location = published
		file.State = model.Ready
		opened, err := s.Open(context.Background(), file.Location)
		require.NoError(t, err)
		defer func() { _ = opened.Close() }()
		data, err := io.ReadAll(opened)
		require.NoError(t, err)
		require.Equal(t, "audio", string(data))
		require.Equal(t, "audio", request(s, http.MethodGet, "/media/"+file.Location.FileID, nil).Body.String())
		_, err = os.Stat(filepath.Join(root, "public", "music", "published.mp3"))
		require.NoError(t, err)
	})
	t.Run("does not open a hashed object as a current file", func(t *testing.T) {
		s, file, root := fixture(t)
		file.State = model.Ready
		sum := sha256.Sum256([]byte(strconv.Itoa(len(file.Location.Bucket)) + ":" + file.Location.Bucket + file.Location.ObjectKey))
		require.NoError(t, os.MkdirAll(filepath.Join(root, "objects"), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(root, "objects", hex.EncodeToString(sum[:])), []byte("legacy"), 0o600))
		_, err := s.Open(context.Background(), file.Location)
		require.ErrorIs(t, err, repository.ErrObjectNotFound)
		public, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location})
		require.NoError(t, err)
		require.Equal(t, http.StatusNotFound, request(s, http.MethodGet, public.URL, nil).Code)
	})
}

func TestCapability(t *testing.T) {
	s, file, _ := fixture(t)
	u := putURL(t, s, file)
	require.Equal(t, http.StatusForbidden, request(s, http.MethodPut, u+"x", strings.NewReader("a")).Code)
	expired := time.Now().Add(-time.Minute).Unix()
	exp := strconv.FormatInt(expired, 10)
	q := url.Values{"expires": {exp}, "limit": {"8"}, "signature": {s.sign(http.MethodPut, file.Location, exp, "8")}}
	require.Equal(t, http.StatusForbidden, request(s, http.MethodPut, "/media/"+file.Location.FileID+"?"+q.Encode(), strings.NewReader("a")).Code)
	file.Location.ObjectKey = "other"
	require.Equal(t, http.StatusForbidden, request(s, http.MethodPut, u, strings.NewReader("a")).Code)
}

func TestPrivateReadCapabilityBinding(t *testing.T) {
	s, file, _ := fixture(t)
	file.Location.Bucket, file.Public = "private", false
	put := putURL(t, s, file)
	require.Equal(t, http.StatusCreated, request(s, http.MethodPut, put, strings.NewReader("audio")).Code)
	file.State = model.Ready
	read, err := s.CreateReadURL(context.Background(), repository.ReadURLInput{File: file.Location, ExpiresAt: time.Now().Add(time.Hour)})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, request(s, http.MethodGet, read.URL, nil).Code)
	require.Equal(t, http.StatusForbidden, request(s, http.MethodGet, "/media/"+file.Location.FileID+"?"+mustQuery(t, put), nil).Code)
	expired := strconv.FormatInt(time.Now().Add(-time.Minute).Unix(), 10)
	query := url.Values{"expires": {expired}, "signature": {s.sign(http.MethodGet, file.Location, expired, "")}}
	require.Equal(t, http.StatusForbidden, request(s, http.MethodGet, "/media/"+file.Location.FileID+"?"+query.Encode(), nil).Code)
	file.Location.ObjectKey = "music/other.mp3"
	require.Equal(t, http.StatusForbidden, request(s, http.MethodGet, "/media/"+file.Location.FileID+"?"+mustQuery(t, read.URL), nil).Code)
	file.State = model.Deleted
	require.Equal(t, http.StatusNotFound, request(s, http.MethodGet, "/media/"+file.Location.FileID+"?"+mustQuery(t, read.URL), nil).Code)
}
