package http_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestTrackAudioUploadHappyFlow(t *testing.T) {
	t.Run("should upload confirm and read a Track over a local HTTP listener", func(t *testing.T) {
		// Arrange
		client := apptest.NewNetworkClient(t)
		created := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodPost, "/api/v1/tracks", map[string]any{
			"title": "Song", "artist": "Artist", "duration_seconds": 42,
		}, http.StatusCreated))
		unauthorized := client.Get("/api/v1/tracks/"+created.ID, nil)
		require.Equal(t, http.StatusUnauthorized, unauthorized.StatusCode)
		_ = apptest.ReadNetworkBody(t, unauthorized)
		started := apptest.DecodeNetworkSuccess[audioUploadData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads", map[string]string{
			"filename": "song.wav",
		}, http.StatusCreated))
		wav := testkit.ValidWAV()

		// Act
		put := client.Put(started.UploadURL, wav)
		require.Equal(t, http.StatusCreated, put.StatusCode, apptest.ReadNetworkBody(t, put))
		confirmed := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads/"+started.FileID+"/confirm", nil, http.StatusOK))
		got := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		audioResponse := client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID+"/audio", nil, http.StatusOK)
		require.Equal(t, "no-store", audioResponse.Header.Get("Cache-Control"))
		audio := apptest.DecodeNetworkSuccess[audioData](t, audioResponse)
		private := client.Get("/media/"+started.FileID, nil)
		require.Equal(t, http.StatusForbidden, private.StatusCode)
		_ = apptest.ReadNetworkBody(t, private)
		rangeResponse := client.Get(audio.URL, map[string]string{"Range": "bytes=0-3"})

		// Assert
		require.Equal(t, "ready", confirmed.State)
		require.Equal(t, started.FileID, confirmed.AudioFileID)
		require.Equal(t, 1, confirmed.DurationSeconds)
		require.Equal(t, created.ID, got.ID)
		require.Equal(t, "Song", got.Title)
		require.Equal(t, "Artist", got.Artist)
		require.Equal(t, "ready", got.State)
		require.Equal(t, started.FileID, got.AudioFileID)
		require.Equal(t, 1, got.DurationSeconds)
		require.NotEmpty(t, audio.URL)
		require.True(t, audio.ExpiresAt.After(time.Now()))
		require.Equal(t, http.StatusPartialContent, rangeResponse.StatusCode)
		require.Equal(t, "bytes 0-3/88244", rangeResponse.Header.Get("Content-Range"))
		require.Equal(t, "RIFF", apptest.ReadNetworkBody(t, rangeResponse))

		// Collection covers are public and serve as the Track display fallback.
		collection := apptest.DecodeNetworkSuccess[struct {
			ID string `json:"id"`
		}](t, client.JSON(http.MethodPost, "/api/v1/collections", map[string]string{"name": "Album", "type": "album"}, http.StatusCreated))
		unauthorizedCollection := client.Get("/api/v1/collections/"+collection.ID, nil)
		require.Equal(t, http.StatusUnauthorized, unauthorizedCollection.StatusCode)
		_ = apptest.ReadNetworkBody(t, unauthorizedCollection)
		cover := apptest.DecodeNetworkSuccess[audioUploadData](t, client.JSON(http.MethodPost, "/api/v1/collections/"+collection.ID+"/cover/uploads", map[string]string{"filename": "cover.webp"}, http.StatusCreated))
		coverPut := client.Put(cover.UploadURL, testkit.CoverWebPBytes(t))
		require.Equal(t, http.StatusCreated, coverPut.StatusCode, apptest.ReadNetworkBody(t, coverPut))
		apptest.DecodeNetworkSuccess[map[string]any](t, client.JSON(http.MethodPost, "/api/v1/collections/"+collection.ID+"/cover/uploads/"+cover.FileID+"/confirm", nil, http.StatusOK))
		apptest.DecodeNetworkSuccess[map[string]any](t, client.JSON(http.MethodPost, "/api/v1/collections/"+collection.ID+"/tracks", map[string]string{"track_id": created.ID}, http.StatusCreated))
		view := apptest.DecodeNetworkSuccess[struct {
			CoverURL        *string `json:"cover_url"`
			DisplayCoverURL *string `json:"display_cover_url"`
		}](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		require.Nil(t, view.CoverURL)
		require.NotNil(t, view.DisplayCoverURL)
		public := client.Get(*view.DisplayCoverURL, nil)
		require.Equal(t, http.StatusOK, public.StatusCode)
		require.NotEmpty(t, apptest.ReadNetworkBody(t, public))

		own := apptest.DecodeNetworkSuccess[audioUploadData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/cover/uploads", map[string]string{"filename": "own.webp"}, http.StatusCreated))
		ownPut := client.Put(own.UploadURL, testkit.CoverWebPBytes(t))
		require.Equal(t, http.StatusCreated, ownPut.StatusCode, apptest.ReadNetworkBody(t, ownPut))
		ownView := apptest.DecodeNetworkSuccess[struct {
			CoverURL        *string `json:"cover_url"`
			DisplayCoverURL *string `json:"display_cover_url"`
		}](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/cover/uploads/"+own.FileID+"/confirm", nil, http.StatusOK))
		require.NotNil(t, ownView.CoverURL)
		require.Equal(t, ownView.CoverURL, ownView.DisplayCoverURL)
		require.NotEqual(t, view.DisplayCoverURL, ownView.DisplayCoverURL)
		removed := client.JSON(http.MethodDelete, "/api/v1/tracks/"+created.ID+"/cover", nil, http.StatusNoContent)
		require.NoError(t, removed.Body.Close())
		after := apptest.DecodeNetworkSuccess[struct {
			DisplayCoverURL *string `json:"display_cover_url"`
		}](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		require.Equal(t, view.DisplayCoverURL, after.DisplayCoverURL)

		playlist := apptest.DecodeNetworkSuccess[struct {
			ID string `json:"id"`
		}](t, client.JSON(http.MethodPost, "/api/v1/playlists", map[string]string{"name": "Mix"}, http.StatusCreated))
		apptest.DecodeNetworkSuccess[map[string]any](t, client.JSON(http.MethodPost, "/api/v1/playlists/"+playlist.ID+"/tracks", map[string]string{"track_id": created.ID}, http.StatusCreated))
		destination := apptest.DecodeNetworkSuccess[struct {
			ID string `json:"id"`
		}](t, client.JSON(http.MethodPost, "/api/v1/collections", map[string]string{"name": "Show", "type": "show"}, http.StatusCreated))
		conflict := client.JSON(http.MethodPost, "/api/v1/collections/"+destination.ID+"/tracks", map[string]string{"track_id": created.ID}, http.StatusConflict)
		_ = apptest.ReadNetworkBody(t, conflict)
		apptest.DecodeNetworkSuccess[map[string]any](t, client.JSON(http.MethodPost, "/api/v1/collections/"+destination.ID+"/tracks", map[string]string{"track_id": created.ID, "move_from_collection_id": collection.ID}, http.StatusCreated))
		deleted := client.JSON(http.MethodDelete, "/api/v1/collections/"+destination.ID, nil, http.StatusNoContent)
		require.NoError(t, deleted.Body.Close())
		retained := apptest.DecodeNetworkSuccess[struct {
			Tracks []struct {
				ID string `json:"id"`
			} `json:"tracks"`
		}](t, client.JSON(http.MethodGet, "/api/v1/playlists/"+playlist.ID, nil, http.StatusOK))
		require.Len(t, retained.Tracks, 1)
		require.Equal(t, created.ID, retained.Tracks[0].ID)
		apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
	})
}

type trackData struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Artist          string `json:"artist"`
	State           string `json:"state"`
	AudioFileID     string `json:"audio_file_id"`
	DurationSeconds int    `json:"duration_seconds"`
}

type audioUploadData struct {
	FileID    string `json:"file_id"`
	UploadURL string `json:"upload_url"`
}

type audioData struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}
