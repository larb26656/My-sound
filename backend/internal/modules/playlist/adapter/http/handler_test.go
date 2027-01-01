package http_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	playlisthttp "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/http"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const playlistsPath = "/api/v1/playlists"

type playlistData struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CoverURL    *string   `json:"cover_url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type playlistTrackData struct {
	ID string `json:"id"`
}

type playlistDetailData struct {
	playlistData
	TrackIDs []string            `json:"track_ids"`
	Tracks   []playlistTrackData `json:"tracks"`
}

type playlistPage struct {
	Data []playlistData `json:"data"`
	Meta struct {
		PageSize   int    `json:"pageSize"`
		NextCursor string `json:"nextCursor"`
	} `json:"meta"`
}

type playlistDetailPage struct {
	Data playlistDetailData `json:"data"`
	Meta struct {
		PageSize   int    `json:"pageSize"`
		NextCursor string `json:"nextCursor"`
	} `json:"meta"`
}

type playlistHTTPFixture struct {
	router *gin.Engine
	pool   *database.Pool
	repo   *playlistsqlite.Repository
}

func newPlaylistRouter(t *testing.T) playlistHTTPFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), nil, pool)
	repo := playlistsqlite.NewRepository(pool)
	router := httpx.NewRouter()
	playlisthttp.NewHandler(service.New(repo, library, nil, pool)).RegisterRoutes(router.Group(playlistsPath))
	return playlistHTTPFixture{router: router, pool: pool, repo: repo}
}

func persistPlaylist(t *testing.T, repo *playlistsqlite.Repository, id, name string, createdAt time.Time) {
	t.Helper()
	playlist := &model.Playlist{Name: name}
	playlist.ID = id
	playlist.CreatedAt = createdAt
	playlist.UpdatedAt = createdAt
	require.NoError(t, repo.Create(context.Background(), playlist))
}

func playlistPath(id string) string { return playlistsPath + "/" + id }

func createPlaylist(t *testing.T, client http.Handler, name string) playlistData {
	t.Helper()
	return testkit.DecodeSuccess[playlistData](t, testkit.Request(t, client, http.MethodPost, playlistsPath, map[string]any{"name": name}, http.StatusCreated))
}

func insertTrack(t *testing.T, pool *database.Pool, id, state string) {
	t.Helper()
	if state == "ready" {
		_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'private',?,?,'[]',100,1,1)`, id, id, id)
		require.NoError(t, err)
		_, err = pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, id, id, id)
		require.NoError(t, err)
		return
	}
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,120,?,1,1)`, id, id, id, state)
	require.NoError(t, err)
}

func playlistTrackIDs(tracks []playlistTrackData) []string {
	ids := make([]string, 0, len(tracks))
	for _, track := range tracks {
		ids = append(ids, track.ID)
	}
	return ids
}

func TestCreatePlaylist(t *testing.T) {
	t.Run("should save the playlist and return its details", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router

		// Act
		created := createPlaylist(t, client, "Mix")

		// Assert
		require.NotEmpty(t, created.ID)
		require.Equal(t, "Mix", created.Name)
		require.Nil(t, created.Description)
		require.Nil(t, created.CoverURL)
		require.False(t, created.CreatedAt.IsZero())
	})

	t.Run("should reject a blank name", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, playlistsPath, map[string]any{"name": " "}, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})
}

func TestListPlaylists(t *testing.T) {
	t.Run("should return an empty list when none exist", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router

		// Act
		listed := testkit.DecodeSuccess[[]playlistData](t, testkit.Request(t, client, http.MethodGet, playlistsPath, nil, http.StatusOK))

		// Assert
		require.NotNil(t, listed)
		require.Empty(t, listed)
	})

	t.Run("should return the newest playlists first", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		persistPlaylist(t, fixture.repo, "older", "Older", base)
		persistPlaylist(t, fixture.repo, "newer", "Newer", base.Add(time.Hour))

		// Act
		listed := testkit.DecodeSuccess[[]playlistData](t, testkit.Request(t, fixture.router, http.MethodGet, playlistsPath, nil, http.StatusOK))

		// Assert
		require.Equal(t, []string{"newer", "older"}, []string{listed[0].ID, listed[1].ID})
		require.Equal(t, "Newer", listed[0].Name)
		require.Equal(t, "Older", listed[1].Name)
	})

	t.Run("should return the next page when a cursor is supplied", func(t *testing.T) {
		client := newPlaylistRouter(t).router
		older := createPlaylist(t, client, "Older")
		newer := createPlaylist(t, client, "Newer")

		one := testkit.Decode[playlistPage](t, testkit.Request(t, client, http.MethodGet, playlistsPath+"?pageSize=1", nil, http.StatusOK))
		two := testkit.Decode[playlistPage](t, testkit.Request(t, client, http.MethodGet, playlistsPath+"?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		require.Len(t, one.Data, 1)
		require.Equal(t, newer.ID, one.Data[0].ID)
		require.NotEmpty(t, one.Meta.NextCursor)
		require.Len(t, two.Data, 1)
		require.Equal(t, older.ID, two.Data[0].ID)
		require.Empty(t, two.Meta.NextCursor)
	})
}

func TestGetPlaylist(t *testing.T) {
	t.Run("should return not found when the playlist is missing", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodGet, playlistPath("missing"), nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should return tracks in playlist order", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		insertTrack(t, fixture.pool, "b", "ready")
		created := createPlaylist(t, fixture.router, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "b"}, http.StatusCreated)
		testkit.Request(t, fixture.router, http.MethodPut, path+"/track-order", map[string]any{"track_ids": []string{"b", "a"}}, http.StatusOK)

		// Act
		got := testkit.DecodeSuccess[playlistDetailData](t, testkit.Request(t, fixture.router, http.MethodGet, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, []string{"b", "a"}, playlistTrackIDs(got.Tracks))
		require.Equal(t, []string{"b", "a"}, got.TrackIDs)
	})

	t.Run("should return the next track page when a cursor is supplied", func(t *testing.T) {
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		insertTrack(t, fixture.pool, "b", "ready")
		created := createPlaylist(t, fixture.router, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "b"}, http.StatusCreated)

		one := testkit.Decode[playlistDetailPage](t, testkit.Request(t, fixture.router, http.MethodGet, path+"?pageSize=1", nil, http.StatusOK))
		two := testkit.Decode[playlistDetailPage](t, testkit.Request(t, fixture.router, http.MethodGet, path+"?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		require.Equal(t, []string{"a"}, playlistTrackIDs(one.Data.Tracks))
		require.Equal(t, []string{"a", "b"}, one.Data.TrackIDs)
		require.NotEmpty(t, one.Meta.NextCursor)
		require.Equal(t, []string{"b"}, playlistTrackIDs(two.Data.Tracks))
		require.Empty(t, two.Meta.NextCursor)
	})
}

func TestEditPlaylist(t *testing.T) {
	t.Run("should save a description and allow clearing it", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router
		created := createPlaylist(t, client, "Mix")
		path := playlistPath(created.ID)

		// Act
		updated := testkit.DecodeSuccess[playlistData](t, testkit.Request(t, client, http.MethodPatch, path, map[string]any{"description": "hello"}, http.StatusOK))
		cleared := testkit.DecodeSuccess[playlistData](t, testkit.Request(t, client, http.MethodPatch, path, map[string]any{"description": nil}, http.StatusOK))

		// Assert
		require.Equal(t, "hello", *updated.Description)
		require.Nil(t, cleared.Description)
	})

	t.Run("should reject invalid edits", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router
		created := createPlaylist(t, client, "Mix")
		path := playlistPath(created.ID)

		for _, tc := range []struct {
			name string
			body any
		}{
			{"a non-string description", map[string]any{"description": 1}},
			{"a blank name", map[string]any{"name": " "}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				// Act
				failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPatch, path, tc.body, http.StatusBadRequest))

				// Assert
				require.Equal(t, "VALIDATION", failure.Code)
			})
		}
	})
}

func TestAddPlaylistTrack(t *testing.T) {
	t.Run("should reject a missing track", func(t *testing.T) {
		// Arrange
		client := newPlaylistRouter(t).router
		created := createPlaylist(t, client, "Mix")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, playlistPath(created.ID)+"/tracks", map[string]any{"track_id": "missing"}, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should reject a track that is not ready", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "draft", "draft")
		created := createPlaylist(t, fixture.router, "Mix")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodPost, playlistPath(created.ID)+"/tracks", map[string]any{"track_id": "draft"}, http.StatusConflict))

		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})

	t.Run("should add a ready track and reject a duplicate", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		first := createPlaylist(t, fixture.router, "Mix")
		second := createPlaylist(t, fixture.router, "Focus")
		path := playlistPath(first.ID)

		// Act
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)
		duplicate := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusConflict))
		testkit.Request(t, fixture.router, http.MethodPost, playlistPath(second.ID)+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)

		// Assert
		require.Equal(t, "CONFLICT", duplicate.Code)
		got := testkit.DecodeSuccess[playlistDetailData](t, testkit.Request(t, fixture.router, http.MethodGet, path, nil, http.StatusOK))
		require.Equal(t, []string{"a"}, playlistTrackIDs(got.Tracks))
	})
}

func TestReorderPlaylistTracks(t *testing.T) {
	t.Run("should reject a duplicate track ID", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		created := createPlaylist(t, fixture.router, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodPut, path+"/track-order", map[string]any{"track_ids": []string{"a", "a"}}, http.StatusConflict))

		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})
}

func TestRemovePlaylistTrack(t *testing.T) {
	t.Run("should remove the track and reject a second removal", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		created := createPlaylist(t, fixture.router, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)

		// Act
		testkit.Request(t, fixture.router, http.MethodDelete, path+"/tracks/a", nil, http.StatusOK)
		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodDelete, path+"/tracks/a", nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
		got := testkit.DecodeSuccess[playlistDetailData](t, testkit.Request(t, fixture.router, http.MethodGet, path, nil, http.StatusOK))
		require.Empty(t, got.Tracks)
	})
}

func TestDeletePlaylist(t *testing.T) {
	t.Run("should delete the playlist and keep its tracks", func(t *testing.T) {
		// Arrange
		fixture := newPlaylistRouter(t)
		insertTrack(t, fixture.pool, "a", "ready")
		created := createPlaylist(t, fixture.router, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, fixture.router, http.MethodPost, path+"/tracks", map[string]any{"track_id": "a"}, http.StatusCreated)

		// Act
		testkit.Request(t, fixture.router, http.MethodDelete, path, nil, http.StatusNoContent)

		// Assert
		failure := testkit.DecodeFailure(t, testkit.Request(t, fixture.router, http.MethodGet, path, nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", failure.Code)
		var count int
		require.NoError(t, fixture.pool.QueryRow(`SELECT count(*) FROM tracks WHERE id='a'`).Scan(&count))
		require.Equal(t, 1, count)
	})
}
