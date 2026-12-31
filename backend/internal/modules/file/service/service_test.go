package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type fixture struct {
	service *Service
	store   *local.Store
	db      *database.Pool
	root    string
}

func TestMarkDeleted(t *testing.T) {
	t.Run("should revoke reads and roll back with the caller transaction", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "public", "covers/example")
		require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
		_, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)
		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})
		require.NoError(t, err)
		rollback := errors.New("rollback")
		err = f.db.WithinTransaction(context.Background(), func(ctx context.Context) error {
			require.NoError(t, f.service.MarkDeleted(ctx, u.FileID))
			return rollback
		})
		require.ErrorIs(t, err, rollback)
		w := httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, read.URL, nil))
		require.Equal(t, http.StatusOK, w.Code)
		require.NoError(t, f.service.MarkDeleted(context.Background(), u.FileID))
		require.NoError(t, f.service.MarkDeleted(context.Background(), u.FileID))
		w = httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, read.URL, nil))
		require.Equal(t, http.StatusNotFound, w.Code)
	})
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := testkit.NewDatabase(t)
	repo := filesqlite.NewRepository(db)
	root := t.TempDir()
	buckets := map[string]bool{"public": true, "private": false}
	store, err := local.NewWithLookups(root, local.LookupFromRepository(repo, buckets), local.LocationLookupFromRepository(repo, buckets), "")
	require.NoError(t, err)
	svc, err := New(repo, store, Config{Buckets: map[string]bool{"public": true, "private": false}, Validators: map[string]Validator{"example": func(_ context.Context, r io.Reader) (string, error) {
		b, err := io.ReadAll(r)
		if err != nil {
			return "", err
		}
		if string(b) != "valid" {
			return "", ErrInvalidContent
		}
		return "image/png", nil
	}}})
	require.NoError(t, err)
	return fixture{service: svc, store: store, db: db, root: root}
}

func start(t *testing.T, f fixture, bucket, key string) api.Upload {
	t.Helper()
	u, err := f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: bucket, ObjectKey: key, OriginalName: "track", AllowedMediaTypes: []string{"image/png"}, ValidatorID: "example", ByteLimit: 10})
	require.NoError(t, err)
	return u
}

func upload(f fixture, u api.Upload, contents string) int {
	w := httptest.NewRecorder()
	f.store.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.PutURL, bytes.NewBufferString(contents)))
	return w.Code
}

func errorCode(t *testing.T, err error, code string) {
	t.Helper()
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
}

func TestGetReadURL(t *testing.T) {
	t.Run("should return an unsigned public URL without expiry", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "public", "covers/public-read")
		require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
		_, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)

		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})

		require.NoError(t, err)
		require.Equal(t, "/media/public/covers/public-read.png", read.URL)
		require.Nil(t, read.ExpiresAt)
		w := httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, read.URL, nil))
		require.Equal(t, http.StatusOK, w.Code)
		legacy := httptest.NewRecorder()
		f.store.ServeHTTP(legacy, httptest.NewRequest(http.MethodGet, "/media/"+u.FileID, nil))
		require.Equal(t, http.StatusOK, legacy.Code)
	})
	t.Run("should return an expiring private URL", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "private", "tracks/private-read")
		require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
		_, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)

		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})

		require.NoError(t, err)
		require.NotNil(t, read.ExpiresAt)
		parsed, err := url.Parse(read.URL)
		require.NoError(t, err)
		require.Equal(t, "/media/private/tracks/private-read.png", parsed.Path)
		require.NotEmpty(t, parsed.Query().Get("signature"))
		unsigned := httptest.NewRecorder()
		f.store.ServeHTTP(unsigned, httptest.NewRequest(http.MethodGet, parsed.Path, nil))
		require.Equal(t, http.StatusForbidden, unsigned.Code)
		legacy := httptest.NewRecorder()
		f.store.ServeHTTP(legacy, httptest.NewRequest(http.MethodGet, "/media/"+u.FileID+"?"+parsed.RawQuery, nil))
		require.Equal(t, http.StatusOK, legacy.Code)
		w := httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, read.URL, nil))
		require.Equal(t, http.StatusOK, w.Code)
	})
}

func TestStartUpload(t *testing.T) {
	f := newFixture(t)
	u := start(t, f, "public", "track/one")
	require.NotEmpty(t, u.FileID)
	require.True(t, u.ExpiresAt.After(time.Now()))
	require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
	_, err := f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: "public", ObjectKey: "track/one", OriginalName: "track", AllowedMediaTypes: []string{"text/plain"}})
	errorCode(t, err, apperr.ResourceConflict.Code)
	_, err = f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: "unknown"})
	errorCode(t, err, apperr.InvalidInput.Code)
}

func TestRenewUpload(t *testing.T) {
	f := newFixture(t)
	u := start(t, f, "public", "track/renew")
	renewed, err := f.service.RenewUpload(context.Background(), api.RenewUploadInput{FileID: u.FileID})
	require.NoError(t, err)
	require.Equal(t, u.FileID, renewed.FileID)
	require.Equal(t, http.StatusCreated, upload(f, renewed, "valid"))
	_, err = f.service.RenewUpload(context.Background(), api.RenewUploadInput{FileID: u.FileID})
	errorCode(t, err, apperr.ResourceConflict.Code)
}

func TestConfirm(t *testing.T) {
	t.Run("rolls ready state back with the caller transaction", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "private", "track/rollback")
		require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
		rollback := errors.New("attachment failed")
		err := f.db.WithinTransaction(context.Background(), func(ctx context.Context) error {
			confirmation, err := f.service.Confirm(ctx, u.FileID)
			require.NoError(t, err)
			require.Equal(t, "image/png", confirmation.File.MediaType)
			return rollback
		})
		require.ErrorIs(t, err, rollback)
		_, err = f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})
		errorCode(t, err, apperr.ResourceNotFound.Code)
		confirmation, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)
		require.Equal(t, int64(5), confirmation.File.Size)
		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})
		require.NoError(t, err)
		require.NotNil(t, read.ExpiresAt)
		w := httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodGet, read.URL, nil))
		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, "valid", w.Body.String())
		var objectKey string
		require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT object_key FROM files WHERE id = ?`, u.FileID).Scan(&objectKey))
		require.Equal(t, "track/rollback.png", objectKey)
		_, err = os.Stat(filepath.Join(f.root, "private", "track", "rollback.png"))
		require.NoError(t, err)
	})
	t.Run("commits a rejection as a result and repeats it", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "public", "track/reject")
		require.Equal(t, http.StatusCreated, upload(f, u, "invalid"))
		var rejected api.Confirmation
		err := f.db.WithinTransaction(context.Background(), func(ctx context.Context) error {
			var err error
			rejected, err = f.service.Confirm(ctx, u.FileID)
			return err
		})
		require.NoError(t, err)
		require.NotEmpty(t, rejected.RejectionReason)
		again, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)
		require.Equal(t, rejected.RejectionReason, again.RejectionReason)
	})
	t.Run("missing bytes leave the file pending", func(t *testing.T) {
		f := newFixture(t)
		u := start(t, f, "public", "track/missing")
		_, err := f.service.Confirm(context.Background(), u.FileID)
		require.ErrorIs(t, err, repository.ErrObjectNotFound)
		require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
		_, err = f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)
	})
	t.Run("detects media type from uploaded bytes", func(t *testing.T) {
		f := newFixture(t)
		u, err := f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: "public", ObjectKey: "image", OriginalName: "image.png", AllowedMediaTypes: []string{"image/png"}})
		require.NoError(t, err)
		w := httptest.NewRecorder()
		f.store.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.PutURL, bytes.NewReader([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"))))
		require.Equal(t, http.StatusCreated, w.Code)
		confirmation, err := f.service.Confirm(context.Background(), u.FileID)
		require.NoError(t, err)
		require.Equal(t, "image/png", confirmation.File.MediaType)
		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: u.FileID})
		require.NoError(t, err)
		require.Nil(t, read.ExpiresAt)
	})
	t.Run("publishes verified extensions rather than the original filename", func(t *testing.T) {
		cases := []struct {
			mediaType string
			extension string
		}{
			{"image/webp", ".webp"},
			{"image/png", ".png"},
			{"audio/mpeg", ".mp3"},
			{"audio/wav", ".wav"},
			{"audio/x-wav", ".wav"},
			{"audio/flac", ".flac"},
			{"audio/ogg", ".ogg"},
			{"audio/mp4", ".m4a"},
		}
		for _, tc := range cases {
			t.Run(tc.mediaType, func(t *testing.T) {
				f := newFixture(t)
				f.service.config.Validators["example"] = func(context.Context, io.Reader) (string, error) {
					return tc.mediaType, nil
				}
				u, err := f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: "private", ObjectKey: "tracks/one/audio/file", OriginalName: "song.bin", AllowedMediaTypes: []string{tc.mediaType}, ValidatorID: "example", ByteLimit: 10})
				require.NoError(t, err)
				require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
				_, err = f.service.Confirm(context.Background(), u.FileID)
				require.NoError(t, err)
				var objectKey string
				require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT object_key FROM files WHERE id = ?`, u.FileID).Scan(&objectKey))
				require.Equal(t, "tracks/one/audio/file"+tc.extension, objectKey)
				_, err = os.Stat(filepath.Join(f.root, "private", "tracks", "one", "audio", "file"+tc.extension))
				require.NoError(t, err)
			})
		}
	})
}

func TestStartUploadRejectsUnsafeRules(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*api.StartUploadInput)
	}{
		{"dot segment", func(i *api.StartUploadInput) { i.ObjectKey = "a/../b" }},
		{"backslash", func(i *api.StartUploadInput) { i.ObjectKey = `a\b` }},
		{"empty segment", func(i *api.StartUploadInput) { i.ObjectKey = "a//b" }},
		{"empty name", func(i *api.StartUploadInput) { i.OriginalName = " " }},
		{"empty media rule", func(i *api.StartUploadInput) { i.AllowedMediaTypes = nil }},
		{"blank media type", func(i *api.StartUploadInput) { i.AllowedMediaTypes = []string{" "} }},
		{"unknown validator", func(i *api.StartUploadInput) { i.ValidatorID = "missing" }},
		{"excessive limit", func(i *api.StartUploadInput) { i.ByteLimit = 51 << 20 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			input := api.StartUploadInput{Bucket: "public", ObjectKey: "track/file", OriginalName: "file", AllowedMediaTypes: []string{"image/png"}}
			tc.mutate(&input)
			_, err := f.service.StartUpload(context.Background(), input)
			errorCode(t, err, apperr.InvalidInput.Code)
		})
	}
}

func TestUploadRuleIsCopied(t *testing.T) {
	f := newFixture(t)
	allowed := []string{"image/png"}
	u, err := f.service.StartUpload(context.Background(), api.StartUploadInput{Bucket: "public", ObjectKey: "cover/copy", OriginalName: "cover", AllowedMediaTypes: allowed, ValidatorID: "example"})
	require.NoError(t, err)
	allowed[0] = "image/jpeg"
	require.Equal(t, http.StatusCreated, upload(f, u, "valid"))
	result, err := f.service.Confirm(context.Background(), u.FileID)
	require.NoError(t, err)
	require.Equal(t, "image/png", result.File.MediaType)
}
