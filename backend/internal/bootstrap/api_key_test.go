package bootstrap_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestHealthzStaysOpenWhenAuthConfigured(t *testing.T) {
	// Arrange
	app := newTestApp(t, "test-secret")
	defer app.Close()

	// Act
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	// Assert
	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestMCPRequiresAuth(t *testing.T) {
	app := newTestApp(t, "mcp-secret")
	defer app.Close()
	denied := httptest.NewRecorder()
	app.Router.ServeHTTP(denied, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	require.Equal(t, http.StatusUnauthorized, denied.Code)
	allowed := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	allowed.Header.Set("Authorization", "Bearer mcp-secret")
	// The request body is intentionally empty; auth must pass before MCP rejects it.
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, allowed)
	require.NotEqual(t, http.StatusUnauthorized, recorder.Code)
}

func newTestApp(t *testing.T, apiKey string) *bootstrap.App {
	t.Helper()
	root := t.TempDir()
	dbPath := filepath.Join(root, "test.db")
	storageRoot := filepath.Join(root, "files")
	seed, err := database.NewPool(context.Background(), dbPath)
	require.NoError(t, err)
	testkit.Migrate(t, seed.DB)
	require.NoError(t, seed.Close())

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	app, err := bootstrap.NewWithConfig(ctx, bootstrap.Config{
		DatabasePath:    dbPath,
		HTTPAddr:        ":0",
		APIKey:          apiKey,
		FileStorageRoot: storageRoot,
		Auth: bootstrap.AuthConfig{
			Username:   "admin",
			Password:   "secret",
			JWTSecret:  "jwt-test-secret",
			AccessTTL:  15 * time.Minute,
			RefreshTTL: 7 * 24 * time.Hour,
		},
	})
	require.NoError(t, err)
	return app
}
