package track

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
		started := apptest.DecodeNetworkSuccess[audioUploadData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads", map[string]string{
			"filename": "song.wav",
		}, http.StatusCreated))
		wav := testkit.ValidWAV()

		// Act
		put := client.Put(started.UploadURL, wav)
		require.Equal(t, http.StatusCreated, put.StatusCode, apptest.ReadNetworkBody(t, put))
		confirmed := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads/"+started.FileID+"/confirm", nil, http.StatusOK))
		got := apptest.DecodeNetworkSuccess[trackData](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		audio := apptest.DecodeNetworkSuccess[audioData](t, client.JSON(http.MethodGet, "/api/v1/tracks/"+created.ID+"/audio", nil, http.StatusOK))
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
