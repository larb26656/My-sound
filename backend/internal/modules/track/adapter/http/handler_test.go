package http_test

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	trackhttp "github.com/larb26656/plot/backend/internal/modules/track/adapter/http"
	tracksqlite "github.com/larb26656/plot/backend/internal/modules/track/adapter/sqlite"
	"github.com/larb26656/plot/backend/internal/modules/track/service"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
	"github.com/larb26656/plot/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type trackData struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	State    string `json:"state"`
	AudioKey string `json:"audio_key"`
}

func newTrackRouter(t *testing.T) *gin.Engine {
	t.Helper()
	pool := testkit.NewDatabase(t)
	router := httpx.NewRouter()
	trackhttp.NewHandler(service.New(tracksqlite.NewRepository(pool))).RegisterRoutes(router.Group("/api/v1/tracks"))
	return router
}

func createTrack(t *testing.T, router *gin.Engine) trackData {
	t.Helper()
	return testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist", "audio_key": "audio/song", "duration_seconds": 42}, http.StatusCreated))
}

func TestCreateTrack(t *testing.T) {
	t.Run("CreatesDraftTrack", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		// Act
		created := createTrack(t, router)
		// Assert
		require.NotEmpty(t, created.ID)
		require.Equal(t, "draft", created.State)
	})
	t.Run("RejectsInvalidInput", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		// Act
		invalid := testkit.DecodeFailure(t, testkit.Request(t, router, http.MethodPost, "/api/v1/tracks", map[string]any{"title": " ", "artist": "Artist", "audio_key": "audio"}, http.StatusBadRequest))
		// Assert
		require.Equal(t, "VALIDATION", invalid.Code)
	})
}

func TestGetTrack(t *testing.T) {
	t.Run("ReturnsTrack", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		created := createTrack(t, router)
		// Act
		got := testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		// Assert
		require.Equal(t, "audio/song", got.AudioKey)
	})
	t.Run("ReturnsNotFoundWhenTrackDoesNotExist", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, router, http.MethodGet, "/api/v1/tracks/missing", nil, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}

func TestEditTrackMetadata(t *testing.T) {
	t.Run("UpdatesMetadata", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		created := createTrack(t, router)
		path := "/api/v1/tracks/" + created.ID
		// Act
		edited := testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodPut, path+"/metadata", map[string]string{"title": "New title", "artist": "New artist"}, http.StatusOK))
		// Assert
		require.Equal(t, "New title", edited.Title)
		persisted := testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
		require.Equal(t, "New artist", persisted.Artist)
	})
}

func TestMarkTrackReady(t *testing.T) {
	t.Run("UpdatesState", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		created := createTrack(t, router)
		path := "/api/v1/tracks/" + created.ID
		// Act
		ready := testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodPost, path+"/ready", nil, http.StatusOK))
		// Assert
		require.Equal(t, "ready", ready.State)
		persisted := testkit.DecodeSuccess[trackData](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
		require.Equal(t, "ready", persisted.State)
	})
}

func TestListTracks(t *testing.T) {
	t.Run("PaginatesAndRejectsInvalidQueries", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		first := createTrack(t, router)
		second := createTrack(t, router)
		type page struct {
			Data []trackData `json:"data"`
			Meta struct {
				NextCursor string `json:"nextCursor"`
				PageSize   int    `json:"pageSize"`
			} `json:"meta"`
		}
		// Act
		one := testkit.Decode[page](t, testkit.Request(t, router, http.MethodGet, "/api/v1/tracks?pageSize=1", nil, http.StatusOK))
		require.Len(t, one.Data, 1)
		require.NotEmpty(t, one.Meta.NextCursor)
		two := testkit.Decode[page](t, testkit.Request(t, router, http.MethodGet, "/api/v1/tracks?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))
		// Assert
		require.Len(t, two.Data, 1)
		require.ElementsMatch(t, []string{first.ID, second.ID}, []string{one.Data[0].ID, two.Data[0].ID})
		require.Empty(t, two.Meta.NextCursor)
		testkit.Request(t, router, http.MethodGet, "/api/v1/tracks?cursor=invalid", nil, http.StatusBadRequest)
		testkit.Request(t, router, http.MethodGet, "/api/v1/tracks?pageSize=0", nil, http.StatusBadRequest)
	})
	t.Run("ReturnsEmptyArray", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)
		// Act
		response := testkit.Request(t, router, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK)
		// Assert
		require.Contains(t, response.Body.String(), `"data":[]`)
	})
}
