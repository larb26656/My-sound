package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestHealthzStaysOpenWhenAuthConfigured(t *testing.T) {
	// Arrange
	app := apptest.NewApp(t)

	// Act
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	// Assert
	require.Equal(t, http.StatusOK, recorder.Code)
}

func TestMCPRequiresAuth(t *testing.T) {
	// Arrange
	app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
		cfg.APIKey = "mcp-secret"
	})

	// Act
	denied := httptest.NewRecorder()
	app.Router.ServeHTTP(denied, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	allowed := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	allowed.Header.Set("Authorization", "Bearer mcp-secret")
	// The request body is intentionally empty; auth must pass before MCP rejects it.
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, allowed)

	// Assert
	require.Equal(t, http.StatusUnauthorized, denied.Code)
	require.NotEqual(t, http.StatusUnauthorized, recorder.Code)
}
