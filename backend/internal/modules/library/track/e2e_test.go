package track

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestTrackAudioUploadHappyFlow(t *testing.T) {
	t.Run("should upload confirm and read a Track over a local HTTP listener", func(t *testing.T) {
		// Arrange
		client := newNetworkClient(t)
		created := decodeSuccess[trackData](t, client.json(http.MethodPost, "/api/v1/tracks", map[string]any{
			"title": "Song", "artist": "Artist", "duration_seconds": 42,
		}, http.StatusCreated))
		started := decodeSuccess[uploadData](t, client.json(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads", map[string]string{
			"filename": "song.wav",
		}, http.StatusCreated))
		wav := validWAV()

		// Act
		put := client.put(started.UploadURL, wav)
		require.Equal(t, http.StatusCreated, put.StatusCode, readBody(t, put))
		confirmed := decodeSuccess[trackData](t, client.json(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads/"+started.FileID+"/confirm", nil, http.StatusOK))
		got := decodeSuccess[trackData](t, client.json(http.MethodGet, "/api/v1/tracks/"+created.ID, nil, http.StatusOK))
		audio := decodeSuccess[audioData](t, client.json(http.MethodGet, "/api/v1/tracks/"+created.ID+"/audio", nil, http.StatusOK))
		rangeResponse := client.get(audio.URL, map[string]string{"Range": "bytes=0-3"})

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
		require.Equal(t, "RIFF", readBody(t, rangeResponse))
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

type uploadData struct {
	FileID    string `json:"file_id"`
	UploadURL string `json:"upload_url"`
}

type audioData struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type networkClient struct {
	t       *testing.T
	baseURL string
	client  *http.Client
	apiKey  string
}

func newNetworkClient(t *testing.T) networkClient {
	t.Helper()
	app := apptest.NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	require.NotEmpty(t, server.URL)
	return networkClient{t: t, baseURL: server.URL, client: server.Client(), apiKey: app.Config.APIKey}
}

func (c networkClient) json(method, path string, body any, status int) *http.Response {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(c.t, err)
		reader = bytes.NewReader(raw)
	}
	request, err := http.NewRequest(method, c.baseURL+path, reader)
	require.NoError(c.t, err)
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	if response.StatusCode != status {
		require.Equal(c.t, status, response.StatusCode, readBody(c.t, response))
	}
	return response
}

func (c networkClient) put(rawURL string, body []byte) *http.Response {
	c.t.Helper()
	request, err := http.NewRequest(http.MethodPut, c.absolute(rawURL), bytes.NewReader(body))
	require.NoError(c.t, err)
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	return response
}

func (c networkClient) get(rawURL string, headers map[string]string) *http.Response {
	c.t.Helper()
	request, err := http.NewRequest(http.MethodGet, c.absolute(rawURL), nil)
	require.NoError(c.t, err)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := c.client.Do(request)
	require.NoError(c.t, err)
	return response
}

func (c networkClient) absolute(raw string) string {
	c.t.Helper()
	parsed, err := url.Parse(raw)
	require.NoError(c.t, err)
	if parsed.IsAbs() {
		return raw
	}
	base, err := url.Parse(c.baseURL)
	require.NoError(c.t, err)
	return base.ResolveReference(parsed).String()
}

func decodeSuccess[T any](t *testing.T, response *http.Response) T {
	t.Helper()
	defer func() { require.NoError(t, response.Body.Close()) }()
	var envelope struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&envelope))
	require.True(t, envelope.Success)
	return envelope.Data
}

func readBody(t *testing.T, response *http.Response) string {
	t.Helper()
	defer func() { require.NoError(t, response.Body.Close()) }()
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return string(body)
}

func validWAV() []byte {
	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	return wav
}
