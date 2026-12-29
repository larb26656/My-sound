package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTrackRoutesRequireAuthentication(t *testing.T) {
	// Arrange
	app := newTestApp(t, "test-secret")
	defer app.Close()

	// Act
	response := httptest.NewRecorder()
	app.Router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil))

	// Assert
	require.Equal(t, http.StatusUnauthorized, response.Code)

	// Act
	authorized := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil)
	request.Header.Set("Authorization", "Bearer test-secret")
	app.Router.ServeHTTP(authorized, request)

	// Assert
	require.Equal(t, http.StatusNotFound, authorized.Code)
}
