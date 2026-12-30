package playlist

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const (
	playlistsPath = "/api/v1/playlists"
	coverWebP     = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="
)

type assembledPlaylistTrackData struct {
	ID              string               `json:"id"`
	CoverURL        *string              `json:"cover_url"`
	DisplayCoverURL *string              `json:"display_cover_url"`
	Collection      *trackCollectionData `json:"collection"`
}

type trackCollectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type assembledPlaylistDetailData struct {
	ID       string                       `json:"id"`
	CoverURL *string                      `json:"cover_url"`
	Tracks   []assembledPlaylistTrackData `json:"tracks"`
}

type collectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func withBearer(app *apptest.App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}

func newPlaylistApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, withBearer(app, app.Config.APIKey)
}

func playlistPath(id string) string { return playlistsPath + "/" + id }

func createPlaylist(t *testing.T, client http.Handler, name string) assembledPlaylistDetailData {
	t.Helper()
	return testkit.DecodeSuccess[assembledPlaylistDetailData](t, testkit.Request(t, client, http.MethodPost, playlistsPath, map[string]any{"name": name}, http.StatusCreated))
}

func insertReadyTrack(t *testing.T, app *apptest.App, title string) string {
	t.Helper()
	id := uuid.NewString()
	_, err := app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'private',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(t, err)
	_, err = app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	require.NoError(t, err)
	return id
}

func createCollection(t *testing.T, client http.Handler, name string) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, client, http.MethodPost, "/api/v1/collections", map[string]any{"name": name, "type": "album"}, http.StatusCreated))
}

func addTrackToCollection(t *testing.T, client http.Handler, collectionID, trackID string) {
	t.Helper()
	testkit.Request(t, client, http.MethodPost, "/api/v1/collections/"+collectionID+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
}

func setCover(t *testing.T, app *apptest.App, client http.Handler, ownerPath string) *string {
	t.Helper()
	image, err := base64.StdEncoding.DecodeString(coverWebP)
	require.NoError(t, err)
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](t, testkit.Request(t, client, http.MethodPost, ownerPath+"/cover/uploads", map[string]string{"filename": "cover.webp"}, http.StatusCreated))
	put := httptest.NewRecorder()
	app.Router.ServeHTTP(put, httptest.NewRequest(http.MethodPut, upload.UploadURL, bytes.NewReader(image)))
	require.Equal(t, http.StatusCreated, put.Code)
	confirmed := testkit.DecodeSuccess[struct {
		CoverURL *string `json:"cover_url"`
	}](t, testkit.Request(t, client, http.MethodPost, ownerPath+"/cover/uploads/"+upload.FileID+"/confirm", nil, http.StatusOK))
	require.NotNil(t, confirmed.CoverURL)
	return confirmed.CoverURL
}

func TestListPlaylistsRequiresAuthentication(t *testing.T) {
	t.Run("should reject the request when credentials are missing", func(t *testing.T) {
		// Arrange
		app, _ := newPlaylistApp(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, app.Router, http.MethodGet, playlistsPath, nil, http.StatusUnauthorized))

		// Assert
		require.Equal(t, "UNAUTHORIZED", failure.Code)
	})
}

func TestGetPlaylist(t *testing.T) {
	t.Run("should include collection and cover fallback in playlist order", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		album, show := createCollection(t, client, "Night Drive"), createCollection(t, client, "Weekly Talk")
		albumCover := setCover(t, app, client, "/api/v1/collections/"+album.ID)
		showCover := setCover(t, app, client, "/api/v1/collections/"+show.ID)
		song, episode, single := insertReadyTrack(t, app, "Song"), insertReadyTrack(t, app, "Episode"), insertReadyTrack(t, app, "Single")
		addTrackToCollection(t, client, album.ID, song)
		addTrackToCollection(t, client, show.ID, episode)
		created := createPlaylist(t, client, "Mix")
		path := playlistPath(created.ID)
		for _, id := range []string{song, episode, single} {
			testkit.Request(t, client, http.MethodPost, path+"/tracks", map[string]any{"track_id": id}, http.StatusCreated)
		}
		testkit.Request(t, client, http.MethodPut, path+"/track-order", map[string]any{"track_ids": []string{single, episode, song}}, http.StatusOK)

		// Act
		got := testkit.DecodeSuccess[assembledPlaylistDetailData](t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, []assembledPlaylistTrackData{
			{ID: single},
			{ID: episode, DisplayCoverURL: showCover, Collection: &trackCollectionData{ID: show.ID, Name: "Weekly Talk", Type: "album"}},
			{ID: song, DisplayCoverURL: albumCover, Collection: &trackCollectionData{ID: album.ID, Name: "Night Drive", Type: "album"}},
		}, got.Tracks)
	})

	t.Run("should keep remaining tracks when a track is deleted", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		kept, removed := insertReadyTrack(t, app, "Kept"), insertReadyTrack(t, app, "Removed")
		created := createPlaylist(t, client, "Mix")
		path := playlistPath(created.ID)
		testkit.Request(t, client, http.MethodPost, path+"/tracks", map[string]any{"track_id": kept}, http.StatusCreated)
		testkit.Request(t, client, http.MethodPost, path+"/tracks", map[string]any{"track_id": removed}, http.StatusCreated)
		testkit.Request(t, client, http.MethodDelete, "/api/v1/tracks/"+removed, nil, http.StatusNoContent)

		// Act
		got := testkit.DecodeSuccess[assembledPlaylistDetailData](t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, []assembledPlaylistTrackData{{ID: kept}}, got.Tracks)
	})
}

func TestPlaylistCoverLifecycle(t *testing.T) {
	app, client := newPlaylistApp(t)
	created := createPlaylist(t, client, "Mix")
	base := playlistPath(created.ID)
	image, err := base64.StdEncoding.DecodeString(coverWebP)
	require.NoError(t, err)
	request := func(method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, r)
		return w
	}
	upload := func(content []byte) string {
		t.Helper()
		w := request(http.MethodPost, base+"/cover/uploads", []byte(`{"filename":"cover.webp"}`))
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		result := testkit.DecodeSuccess[struct {
			ID  string `json:"file_id"`
			URL string `json:"upload_url"`
		}](t, w)
		require.Equal(t, http.StatusCreated, request(http.MethodPut, result.URL, content).Code)
		return result.ID
	}
	issued := func() string {
		t.Helper()
		got := testkit.DecodeSuccess[assembledPlaylistDetailData](t, testkit.Request(t, client, http.MethodGet, base, nil, http.StatusOK))
		require.NotNil(t, got.CoverURL)
		return *got.CoverURL
	}
	first := upload(image)
	require.Equal(t, http.StatusOK, request(http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil).Code)
	firstURL := issued()
	w := request(http.MethodGet, firstURL, nil)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "public, max-age=86400", w.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+first, nil).Code)
	second := upload(image)
	_, err = app.Pool.ExecContext(t.Context(), `CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
	require.NoError(t, err)
	require.Equal(t, http.StatusInternalServerError, request(http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil).Code)
	require.Equal(t, http.StatusOK, request(http.MethodGet, firstURL, nil).Code)
	require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+first, nil).Code)
	var state string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, second).Scan(&state))
	require.Equal(t, "pending", state)
	_, err = app.Pool.ExecContext(t.Context(), `DROP TRIGGER reject_cover`)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, request(http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, firstURL, nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+first, nil).Code)
	secondURL := issued()
	require.Equal(t, http.StatusOK, request(http.MethodGet, secondURL, nil).Code)
	require.Equal(t, http.StatusNoContent, request(http.MethodDelete, base+"/cover", nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, secondURL, nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+second, nil).Code)
	invalid := upload([]byte("bad"))
	require.Equal(t, http.StatusBadRequest, request(http.MethodPost, base+"/cover/uploads/"+invalid+"/confirm", nil).Code)
	third := upload(image)
	require.Equal(t, http.StatusOK, request(http.MethodPost, base+"/cover/uploads/"+third+"/confirm", nil).Code)
	thirdURL := issued()
	require.Equal(t, http.StatusOK, request(http.MethodGet, thirdURL, nil).Code)
	require.Equal(t, http.StatusNoContent, request(http.MethodDelete, base, nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, thirdURL, nil).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+third, nil).Code)
}
