package playlist

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const playlistsPath = "/api/v1/playlists"

type playlistTrackResponse struct {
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

type playlistDetailResponse struct {
	ID       string                  `json:"id"`
	CoverURL *string                 `json:"cover_url"`
	Tracks   []playlistTrackResponse `json:"tracks"`
}

type collectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func newPlaylistApp(t *testing.T) (*apptest.App, http.Handler) {
	t.Helper()
	app := apptest.NewApp(t)
	return app, apptest.WithBearer(app, app.Config.APIKey)
}

func playlistPath(id string) string { return playlistsPath + "/" + id }

func createPlaylist(t *testing.T, client http.Handler, name string) playlistDetailResponse {
	t.Helper()
	return testkit.DecodeSuccess[playlistDetailResponse](t, testkit.Request(t, client, http.MethodPost, playlistsPath, map[string]any{"name": name}, http.StatusCreated))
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

func media(app *apptest.App, method, url string, body []byte) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w
}

func uploadCover(t *testing.T, app *apptest.App, client http.Handler, ownerPath string, content []byte) string {
	t.Helper()
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](t, testkit.Request(t, client, http.MethodPost, ownerPath+"/cover/uploads", map[string]string{"filename": "cover.webp"}, http.StatusCreated))
	require.Equal(t, http.StatusCreated, media(app, http.MethodPut, upload.UploadURL, content).Code)
	return upload.FileID
}

func setCover(t *testing.T, app *apptest.App, client http.Handler, ownerPath string) *string {
	t.Helper()
	fileID := uploadCover(t, app, client, ownerPath, testkit.CoverWebPBytes(t))
	confirmed := testkit.DecodeSuccess[struct {
		CoverURL *string `json:"cover_url"`
	}](t, testkit.Request(t, client, http.MethodPost, ownerPath+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusOK))
	require.NotNil(t, confirmed.CoverURL)
	return confirmed.CoverURL
}

func issuedCover(t *testing.T, client http.Handler, path string) string {
	t.Helper()
	got := testkit.DecodeSuccess[playlistDetailResponse](t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusOK))
	require.NotNil(t, got.CoverURL)
	return *got.CoverURL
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
		got := testkit.DecodeSuccess[playlistDetailResponse](t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, []playlistTrackResponse{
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
		got := testkit.DecodeSuccess[playlistDetailResponse](t, testkit.Request(t, client, http.MethodGet, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, []playlistTrackResponse{{ID: kept}}, got.Tracks)
	})
}

func TestPlaylistCoverLifecycle(t *testing.T) {
	t.Run("should serve a confirmed cover from its public URL and File ID", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		fileID := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusOK)
		coverURL := issuedCover(t, client, base)
		served := media(app, http.MethodGet, coverURL, nil)

		// Assert
		require.Equal(t, http.StatusOK, served.Code)
		require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
		require.Equal(t, http.StatusOK, media(app, http.MethodGet, "/media/"+fileID, nil).Code)
	})

	t.Run("should keep the previous cover when replacing it fails", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		first := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusOK)
		firstURL := issuedCover(t, client, base)
		second := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))
		_, err := app.Pool.ExecContext(t.Context(), `CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
		require.NoError(t, err)

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, http.StatusOK, media(app, http.MethodGet, firstURL, nil).Code)
		require.Equal(t, http.StatusOK, media(app, http.MethodGet, "/media/"+first, nil).Code)
		var state string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, second).Scan(&state))
		require.Equal(t, "pending", state)
	})

	t.Run("should retire the previous cover after a successful replacement", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		first := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+first+"/confirm", nil, http.StatusOK)
		firstURL := issuedCover(t, client, base)
		second := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))

		// Act
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+second+"/confirm", nil, http.StatusOK)

		// Assert
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, firstURL, nil).Code)
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, "/media/"+first, nil).Code)
		require.Equal(t, http.StatusOK, media(app, http.MethodGet, issuedCover(t, client, base), nil).Code)
	})

	t.Run("should stop serving the cover after it is removed", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		fileID := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusOK)
		coverURL := issuedCover(t, client, base)

		// Act
		testkit.Request(t, client, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, coverURL, nil).Code)
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, "/media/"+fileID, nil).Code)
	})

	t.Run("should reject an invalid cover image", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		invalid := uploadCover(t, app, client, base, []byte("bad"))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+invalid+"/confirm", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should stop serving the cover after the playlist is deleted", func(t *testing.T) {
		// Arrange
		app, client := newPlaylistApp(t)
		created := createPlaylist(t, client, "Mix")
		base := playlistPath(created.ID)
		fileID := uploadCover(t, app, client, base, testkit.CoverWebPBytes(t))
		testkit.Request(t, client, http.MethodPost, base+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusOK)
		coverURL := issuedCover(t, client, base)

		// Act
		testkit.Request(t, client, http.MethodDelete, base, nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, coverURL, nil).Code)
		require.Equal(t, http.StatusNotFound, media(app, http.MethodGet, "/media/"+fileID, nil).Code)
	})
}
