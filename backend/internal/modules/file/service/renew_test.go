package service_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	file "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestRenewExpiredUploadKeepsFileAndLimit(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	service, err := newService(testkit.NewDatabase(t), testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	original, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Private, Key: "music/a", OriginalName: "a", AllowedMediaTypes: []string{"audio/mpeg"}, ByteLimit: 3, Lifetime: time.Minute})
	require.NoError(t, err)
	now = now.Add(time.Minute)
	renewed, err := service.Renew(context.Background(), original.ID, 2*time.Minute)
	require.NoError(t, err)
	require.Equal(t, original.ID, renewed.ID)
	require.Equal(t, now.Add(2*time.Minute), renewed.ExpiresAt)
	response := httptest.NewRecorder()
	service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, original.URL, bytes.NewBufferString("abc")))
	require.Equal(t, http.StatusNotFound, response.Code)
	response = httptest.NewRecorder()
	service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, renewed.URL, bytes.NewBufferString("abcd")))
	require.Equal(t, http.StatusRequestEntityTooLarge, response.Code)
	response = httptest.NewRecorder()
	service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, renewed.URL, bytes.NewBufferString("abc")))
	require.Equal(t, http.StatusCreated, response.Code)
}

func TestRenewRejectsCompletedObject(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	service, err := newService(testkit.NewDatabase(t), testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	upload, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "a", OriginalName: "a", AllowedMediaTypes: []string{"text/plain"}, Lifetime: time.Minute})
	require.NoError(t, err)
	response := httptest.NewRecorder()
	service.ServeHTTP(response, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("content")))
	require.Equal(t, http.StatusCreated, response.Code)
	now = now.Add(time.Minute)
	_, err = service.Renew(context.Background(), upload.ID, 0)
	require.ErrorIs(t, err, file.ErrObjectExists)
}

func TestRenewRejectsElapsedConfirmationWindowAndInvalidLifetime(t *testing.T) {
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	service, err := newService(testkit.NewDatabase(t), testFileConfig{Root: t.TempDir(), Now: func() time.Time { return now }})
	require.NoError(t, err)
	upload, err := service.Start(context.Background(), file.StartRequest{Bucket: file.Public, Key: "a", OriginalName: "a", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	_, err = service.Renew(context.Background(), upload.ID, -time.Second)
	require.ErrorIs(t, err, file.ErrInvalidPolicy)
	_, err = service.Renew(context.Background(), upload.ID, 25*time.Hour)
	require.ErrorIs(t, err, file.ErrInvalidPolicy)
	now = now.Add(24 * time.Hour)
	_, err = service.Renew(context.Background(), upload.ID, 0)
	require.ErrorIs(t, err, file.ErrUploadIneligible)
	_, err = service.Renew(context.Background(), "missing", 0)
	require.ErrorIs(t, err, file.ErrNotFound)
}
