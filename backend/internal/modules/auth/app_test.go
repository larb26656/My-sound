package auth

import (
	"net/http"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestLoginIsPublic(t *testing.T) {
	t.Run("should accept login without credentials on the assembled app", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t)

		// Act
		tokens := testkit.DecodeSuccess[struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}](t, testkit.Request(t, app.Router, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "admin",
			"password": "secret",
		}, http.StatusOK))

		// Assert
		require.NotEmpty(t, tokens.AccessToken)
		require.NotEmpty(t, tokens.RefreshToken)
	})
}
