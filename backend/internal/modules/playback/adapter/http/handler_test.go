package http_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	playbackhttp "github.com/larb26656/My-sound/backend/internal/modules/playback/adapter/http"
	playbacksqlite "github.com/larb26656/My-sound/backend/internal/modules/playback/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playback/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const tracksPath = "/api/v1/tracks"

type progressData struct {
	TrackID         string    `json:"trackId"`
	PositionSeconds int       `json:"positionSeconds"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type playbackHTTPFixture struct {
	router *gin.Engine
	pool   *database.Pool
}

func newPlaybackRouter(t *testing.T) playbackHTTPFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), nil, pool)
	router := httpx.NewRouter()
	handler := playbackhttp.NewHandler(service.New(playbacksqlite.NewRepository(pool), library, pool))
	handler.RegisterRoutes(router.Group(tracksPath))
	handler.RegisterLatestRoute(router.Group("/api/v1/playback"))
	return playbackHTTPFixture{router: router, pool: pool}
}

func insertTrack(t *testing.T, pool *database.Pool, id string, duration int) {
	t.Helper()
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,?,'draft',1,1)`, id, id, id, duration)
	require.NoError(t, err)
}

func progressPath(trackID string) string { return tracksPath + "/" + trackID + "/progress" }

func TestGetProgress(t *testing.T) {
	t.Run("should return not found when progress is missing", func(t *testing.T) {
		// Arrange
		fixture := newPlaybackRouter(t)
		insertTrack(t, fixture.pool, "track", 180)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodGet, progressPath("track"), nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})
}

func TestSaveProgress(t *testing.T) {
	t.Run("should return not found when the track is missing", func(t *testing.T) {
		// Arrange
		client := newPlaybackRouter(t).router

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPut, progressPath("missing"), map[string]any{"positionSeconds": 1}, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should reject invalid positions", func(t *testing.T) {
		// Arrange
		fixture := newPlaybackRouter(t)
		insertTrack(t, fixture.pool, "track", 180)
		path := progressPath("track")

		for _, body := range []string{`{}`, `{"positionSeconds":null}`, `{"positionSeconds":-1}`, `{"positionSeconds":181}`, `{"positionSeconds":1.5}`} {
			t.Run(body, func(t *testing.T) {
				// Act
				failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodPut, path, body, http.StatusBadRequest))

				// Assert
				require.Equal(t, "VALIDATION", failure.Code)
			})
		}
	})

	t.Run("should save positions within the track duration", func(t *testing.T) {
		// Arrange
		fixture := newPlaybackRouter(t)
		insertTrack(t, fixture.pool, "track", 180)
		path := progressPath("track")

		for _, position := range []int{125, 0, 180, 42} {
			saved := testkit.DecodeSuccess[progressData](t, testkit.Request(t, fixture.router, http.MethodPut, path, map[string]any{"positionSeconds": position}, http.StatusOK))
			require.Equal(t, "track", saved.TrackID)
			require.Equal(t, position, saved.PositionSeconds)
			require.False(t, saved.UpdatedAt.IsZero())
		}

		got := testkit.DecodeSuccess[progressData](t, testkit.Request(t, fixture.router, http.MethodGet, path, nil, http.StatusOK))
		require.Equal(t, "track", got.TrackID)
		require.Equal(t, 42, got.PositionSeconds)
		require.False(t, got.UpdatedAt.IsZero())
	})
}

func TestGetLatestProgress(t *testing.T) {
	t.Run("should return not found when no progress exists", func(t *testing.T) {
		failure := testkit.DecodeFailure(t, testkit.Request(t, newPlaybackRouter(t).router, http.MethodGet, "/api/v1/playback", nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should return the most recently saved progress", func(t *testing.T) {
		fixture := newPlaybackRouter(t)
		insertTrack(t, fixture.pool, "first", 180)
		insertTrack(t, fixture.pool, "second", 180)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("first"), map[string]any{"positionSeconds": 10}, http.StatusOK)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("second"), map[string]any{"positionSeconds": 20}, http.StatusOK)

		got := testkit.DecodeSuccess[progressData](t, testkit.Request(t, fixture.router, http.MethodGet, "/api/v1/playback", nil, http.StatusOK))

		require.Equal(t, "second", got.TrackID)
		require.Equal(t, 20, got.PositionSeconds)
	})

	t.Run("should keep only the three most recently saved tracks", func(t *testing.T) {
		fixture := newPlaybackRouter(t)
		for _, id := range []string{"first", "second", "third", "fourth"} {
			insertTrack(t, fixture.pool, id, 180)
		}
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("first"), map[string]any{"positionSeconds": 10}, http.StatusOK)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("second"), map[string]any{"positionSeconds": 20}, http.StatusOK)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("third"), map[string]any{"positionSeconds": 30}, http.StatusOK)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("fourth"), map[string]any{"positionSeconds": 40}, http.StatusOK)

		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodGet, progressPath("first"), nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
		for _, id := range []string{"second", "third", "fourth"} {
			got := testkit.DecodeSuccess[progressData](t, testkit.Request(t, fixture.router, http.MethodGet, progressPath(id), nil, http.StatusOK))
			require.Equal(t, id, got.TrackID)
		}
		latest := testkit.DecodeSuccess[progressData](t, testkit.Request(t, fixture.router, http.MethodGet, "/api/v1/playback", nil, http.StatusOK))
		require.Equal(t, "fourth", latest.TrackID)
		require.Equal(t, 40, latest.PositionSeconds)
	})
}

func TestDeleteProgress(t *testing.T) {
	t.Run("should return not found when the track is missing", func(t *testing.T) {
		failure := testkit.DecodeFailure(t, testkit.Request(t, newPlaybackRouter(t).router, http.MethodDelete, progressPath("missing"), nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should discard saved progress", func(t *testing.T) {
		fixture := newPlaybackRouter(t)
		insertTrack(t, fixture.pool, "track", 180)
		testkit.Request(t, fixture.router, http.MethodPut, progressPath("track"), map[string]any{"positionSeconds": 42}, http.StatusOK)

		testkit.Request(t, fixture.router, http.MethodDelete, progressPath("track"), nil, http.StatusNoContent)

		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodGet, progressPath("track"), nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
		latest := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodGet, "/api/v1/playback", nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", latest.Code)
	})
}
