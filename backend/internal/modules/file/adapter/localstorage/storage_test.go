package localstorage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
	fileservice "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/stretchr/testify/require"
)

type testAccess struct{ uploads int }

func (a *testAccess) BeginUpload(context.Context, string) (int64, func(), error) {
	a.uploads++
	return 100, func() {}, nil
}

func (*testAccess) ReadAccess(context.Context, string, fileapi.Bucket) (string, error) {
	return "", fileservice.ErrNotFound
}

func TestHandlerValidatesLocalUploadCapabilities(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	storage, err := New(root)
	require.NoError(t, err)
	access := &testAccess{}
	handler := storage.Handler(access, func() time.Time { return now })
	target, err := storage.PresignPut("file-1", now.Add(time.Minute))
	require.NoError(t, err)

	wrongMethod := httptest.NewRecorder()
	handler.ServeHTTP(wrongMethod, httptest.NewRequest(http.MethodGet, strings.Replace(target.URL, "/media/upload/", "/media/private/", 1), nil))
	require.Equal(t, http.StatusNotFound, wrongMethod.Code)
	require.Zero(t, access.uploads)

	wrongID := httptest.NewRecorder()
	handler.ServeHTTP(wrongID, httptest.NewRequest(http.MethodPut, strings.Replace(target.URL, "file-1", "file-2", 1), strings.NewReader("body")))
	require.Equal(t, http.StatusNotFound, wrongID.Code)
	require.Zero(t, access.uploads)

	storage, err = New(root)
	require.NoError(t, err)
	handler = storage.Handler(access, func() time.Time { return now })
	valid := httptest.NewRecorder()
	handler.ServeHTTP(valid, httptest.NewRequest(http.MethodPut, target.URL, strings.NewReader("body")))
	require.Equal(t, http.StatusCreated, valid.Code)
	require.Equal(t, 1, access.uploads)

	now = now.Add(time.Minute)
	expired := httptest.NewRecorder()
	handler.ServeHTTP(expired, httptest.NewRequest(http.MethodPut, target.URL, strings.NewReader("body")))
	require.Equal(t, http.StatusNotFound, expired.Code)
	require.Equal(t, 1, access.uploads)
}
