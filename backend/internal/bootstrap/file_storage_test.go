package bootstrap_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/plot/backend/internal/bootstrap"
	"github.com/larb26656/plot/backend/internal/platform/database"
	"github.com/larb26656/plot/backend/internal/testkit"

	filelocalstorage "github.com/larb26656/plot/backend/internal/modules/file/adapter/localstorage"
	filesqlite "github.com/larb26656/plot/backend/internal/modules/file/adapter/sqlite"
	fileservice "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/stretchr/testify/require"
)

func TestFileUploadIsMountedWithoutAuthentication(t *testing.T) {
	app := newTestApp(t, "secret")
	upload, err := app.Files.Start(context.Background(), fileservice.StartRequest{Bucket: fileservice.Public, Key: "tracks/a", OriginalName: "a", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	response := httptest.NewRecorder()
	app.Router.ServeHTTP(response, httptest.NewRequest(http.MethodPut, upload.URL, bytes.NewBufferString("data")))
	require.Equal(t, http.StatusCreated, response.Code)
}

func TestFileCleanupRunsAtStartup(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "files.db")
	seed, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	testkit.Migrate(t, seed.DB)
	storage, err := filelocalstorage.New(filepath.Join(dir, "objects"))
	require.NoError(t, err)
	svc, err := fileservice.New(seed, filesqlite.NewRepository(seed), storage, fileservice.Config{Now: func() time.Time { return time.Now().Add(-49 * time.Hour) }})
	require.NoError(t, err)
	u, err := svc.Start(ctx, fileservice.StartRequest{Bucket: fileservice.Public, Key: "expired", OriginalName: "x", AllowedMediaTypes: []string{"text/plain"}})
	require.NoError(t, err)
	require.NoError(t, seed.Close())
	app, err := bootstrap.NewWithConfig(ctx, bootstrap.Config{DatabasePath: path, FileStorageRoot: filepath.Join(dir, "objects")})
	require.NoError(t, err)
	defer app.Close()
	_, err = app.Files.Verify(ctx, u.ID)
	require.ErrorIs(t, err, fileservice.ErrNotFound)
}
