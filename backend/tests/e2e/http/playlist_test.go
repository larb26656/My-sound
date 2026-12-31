package http_test

import (
	"net/http"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestPlaylistHappyFlow(t *testing.T) {
	t.Run("should add a ready Track and read the Playlist over a local HTTP listener", func(t *testing.T) {
		// Arrange
		client := apptest.NewNetworkClient(t)
		track := readyTrack(t, client)
		other := readyTrack(t, client)
		unauthorized := client.Get("/api/v1/playlists", nil)
		require.Equal(t, http.StatusUnauthorized, unauthorized.StatusCode)
		require.NoError(t, unauthorized.Body.Close())
		created := apptest.DecodeNetworkSuccess[playlistData](t, client.JSON(http.MethodPost, "/api/v1/playlists", map[string]string{
			"name": "Mix",
		}, http.StatusCreated))

		// Act
		added := apptest.DecodeNetworkSuccess[playlistData](t, client.JSON(http.MethodPost, "/api/v1/playlists/"+created.ID+"/tracks", map[string]string{
			"track_id": track.ID,
		}, http.StatusCreated))
		require.NoError(t, client.JSON(http.MethodPost, "/api/v1/playlists/"+created.ID+"/tracks", map[string]string{"track_id": other.ID}, http.StatusCreated).Body.Close())
		require.NoError(t, client.JSON(http.MethodPut, "/api/v1/playlists/"+created.ID+"/track-order", map[string]any{"track_ids": []string{other.ID, track.ID}}, http.StatusOK).Body.Close())
		got := apptest.DecodeNetworkSuccess[playlistDetailData](t, client.JSON(http.MethodGet, "/api/v1/playlists/"+created.ID, nil, http.StatusOK))

		// Assert
		require.Equal(t, created.ID, added.ID)
		require.Equal(t, "Mix", added.Name)
		require.Equal(t, created.ID, got.ID)
		require.Equal(t, "Mix", got.Name)
		require.Len(t, got.Tracks, 2)
		require.Equal(t, other.ID, got.Tracks[0].ID)
		require.Equal(t, track.ID, got.Tracks[1].ID)
	})
}

func readyTrack(t *testing.T, client apptest.NetworkClient) trackData {
	t.Helper()
	created := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodPost, "/api/v1/tracks", map[string]any{
		"title": "Song", "artist": "Artist", "duration_seconds": 42,
	}, http.StatusCreated))
	started := apptest.DecodeNetworkSuccess[uploadData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads", map[string]string{
		"filename": "song.wav",
	}, http.StatusCreated))
	put := client.Put(started.UploadURL, testkit.ValidWAV())
	require.Equal(t, http.StatusCreated, put.StatusCode, apptest.ReadNetworkBody(t, put))
	confirmed := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads/"+started.FileID+"/confirm", nil, http.StatusOK))
	require.Equal(t, "ready", confirmed.State)
	return confirmed
}

type trackData struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	State           string `json:"state"`
	DurationSeconds int    `json:"duration_seconds"`
}

type uploadData struct {
	FileID    string `json:"file_id"`
	UploadURL string `json:"upload_url"`
}

type playlistData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type playlistTrackData struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	DurationSeconds int    `json:"duration_seconds"`
	State           string `json:"state"`
}

type playlistDetailData struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	Tracks []playlistTrackData `json:"tracks"`
}
