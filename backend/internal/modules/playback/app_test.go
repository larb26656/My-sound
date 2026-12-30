package playback

import (
	"net/http"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func withBearer(app *apptest.App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}

func newPlaybackApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, withBearer(app, app.Config.APIKey)
}

func TestPlaybackProgressRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, client := newPlaybackApp(t)
		created := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, client, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist", "duration_seconds": 180}, http.StatusCreated))
		path := "/api/v1/tracks/" + created.ID + "/progress"

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, app.Router, http.MethodGet, path, nil, http.StatusUnauthorized))

		// Assert
		require.Equal(t, "UNAUTHORIZED", failure.Code)
	})
}

func TestPlaybackProgressRemovedWhenTrackIsDeleted(t *testing.T) {
	t.Run("should return not found after the track is deleted", func(t *testing.T) {
		// Arrange
		app, client := newPlaybackApp(t)
		created := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, client, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist", "duration_seconds": 180}, http.StatusCreated))
		path := "/api/v1/tracks/" + created.ID + "/progress"
		testkit.Request(t, client, http.MethodPut, path, map[string]any{"positionSeconds": 42}, http.StatusOK)

		// Act
		_, err := app.Pool.Exec(`DELETE FROM tracks WHERE id = ?`, created.ID)

		// Assert
		require.NoError(t, err)
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
	})
}
