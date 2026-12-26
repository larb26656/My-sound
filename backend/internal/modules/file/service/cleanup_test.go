package service_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	file "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestCleanupExpiredPendingUploads(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	s, err := newService(testkit.NewDatabase(t), testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	req := file.StartRequest{Bucket: file.Public, Key: "expired", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}}
	upload, err := s.Start(ctx, req)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	now = now.Add(48*time.Hour + time.Second)
	require.NoError(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, upload.ID)
	require.ErrorIs(t, err, file.ErrNotFound)
	_, err = s.Start(ctx, req)
	require.NoError(t, err)
}

func TestCleanupProtectsRenewedUpload(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	s, err := newService(testkit.NewDatabase(t), testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	req := file.StartRequest{Bucket: file.Public, Key: "renewed", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}}
	upload, err := s.Start(ctx, req)
	require.NoError(t, err)
	now = now.Add(23*time.Hour + 59*time.Minute)
	renewed, err := s.Renew(ctx, upload.ID, time.Hour)
	require.NoError(t, err)
	now = now.Add(2 * time.Minute)
	require.NoError(t, s.Cleanup(ctx))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, renewed.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	now = now.Add(24 * time.Hour)
	require.NoError(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, upload.ID)
	require.ErrorIs(t, err, file.ErrNotFound)
}

func TestCleanupRejectedReasonAndRemovalRetry(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	root := t.TempDir()
	s, err := newService(testkit.NewDatabase(t), testFileConfig{Root: root, Now: func() time.Time { return now }})
	require.NoError(t, err)
	req := file.StartRequest{Bucket: file.Private, Key: "rejected", OriginalName: "x", AllowedMediaTypes: []string{"image/png"}}
	u, err := s.Start(ctx, req)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("not an image")))
	require.Equal(t, http.StatusCreated, w.Code)
	_, err = s.Verify(ctx, u.ID)
	var rejected *file.Rejection
	require.ErrorAs(t, err, &rejected)
	reason := rejected.Reason
	require.NoError(t, s.Cleanup(ctx))
	objectPath := filepath.Join(root, u.ID)
	_, err = os.Stat(objectPath)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = s.Verify(ctx, u.ID)
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, reason, rejected.Reason)
	require.NoError(t, os.Mkdir(objectPath, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(objectPath, "block"), []byte("x"), 0o600))
	now = now.Add(25 * time.Hour)
	require.Error(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, u.ID)
	require.ErrorAs(t, err, &rejected)
	require.Equal(t, reason, rejected.Reason)
	require.NoError(t, os.RemoveAll(objectPath))
	require.NoError(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, u.ID)
	require.ErrorIs(t, err, file.ErrNotFound)
}

func TestCleanupPreservesReadyFiles(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	db := testkit.NewDatabase(t)
	root := t.TempDir()
	s, err := newService(db, testFileConfig{Root: root, Now: func() time.Time { return now }})
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "ready", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, bytes.NewBufferString("hello")))
	require.Equal(t, http.StatusCreated, w.Code)
	v, err := s.Verify(ctx, u.ID)
	require.NoError(t, err)
	require.NoError(t, db.WithinTransaction(ctx, func(tx context.Context) error { return s.Confirm(tx, v) }))
	now = now.Add(25 * time.Hour)
	require.NoError(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, u.ID)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(root, u.ID))
	require.NoError(t, err)
	require.Equal(t, "hello", string(data))
}

func TestCleanupSkipsActiveTransfer(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	root := t.TempDir()
	s, err := newService(testkit.NewDatabase(t), testFileConfig{Root: root, Now: func() time.Time { return now }})
	require.NoError(t, err)
	u, err := s.Start(ctx, file.StartRequest{Bucket: file.Public, Key: "active", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	reader, writer := io.Pipe()
	request := httptest.NewRequest(http.MethodPut, u.URL, reader)
	response := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { s.ServeHTTP(response, request); close(done) }()
	_, err = writer.Write([]byte("hello"))
	require.NoError(t, err)
	now = now.Add(25 * time.Hour)
	require.NoError(t, s.Cleanup(ctx))
	require.NoError(t, writer.Close())
	<-done
	require.Equal(t, http.StatusCreated, response.Code)
	_, err = os.Stat(filepath.Join(root, u.ID))
	require.NoError(t, err)
	_, err = s.Verify(ctx, u.ID)
	require.ErrorIs(t, err, file.ErrUploadIneligible)
	now = now.Add(24 * time.Hour)
	require.NoError(t, s.Cleanup(ctx))
	_, err = s.Verify(ctx, u.ID)
	require.ErrorIs(t, err, file.ErrNotFound)
}

func TestRestartRemovesInterruptedUploadTemporaryFiles(t *testing.T) {
	root := t.TempDir()
	db := testkit.NewDatabase(t)
	_, err := newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	orphan := filepath.Join(root, ".upload-interrupted")
	require.NoError(t, os.WriteFile(orphan, []byte("partial"), 0o600))
	_, err = newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	_, err = os.Stat(orphan)
	require.True(t, errors.Is(err, os.ErrNotExist))
}

func TestRestartCleanupPreservesActiveUpload(t *testing.T) {
	root := t.TempDir()
	db := testkit.NewDatabase(t)
	s, err := newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	u, err := s.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "active-restart", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	reader, writer := io.Pipe()
	done := make(chan int, 1)
	go func() {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodPut, u.URL, reader))
		done <- w.Code
	}()
	_, err = writer.Write([]byte("hello"))
	require.NoError(t, err)
	_, err = newService(db, testFileConfig{Root: root})
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.Equal(t, http.StatusCreated, <-done)
	data, err := os.ReadFile(filepath.Join(root, u.ID))
	require.NoError(t, err)
	require.Equal(t, "hello", string(data))
}
