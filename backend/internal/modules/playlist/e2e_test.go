package playlist

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestPlaylistHappyFlow(t *testing.T) {
	t.Run("should add a ready Track and read the Playlist over a local HTTP listener", func(t *testing.T) {
		// Arrange
		client := newNetworkClient(t)
		track := readyTrack(t, client)
		created := decodeSuccess[playlistData](t, client.json(http.MethodPost, "/api/v1/playlists", map[string]string{
			"name": "Mix",
		}, http.StatusCreated))

		// Act
		added := decodeSuccess[playlistData](t, client.json(http.MethodPost, "/api/v1/playlists/"+created.ID+"/tracks", map[string]string{
			"track_id": track.ID,
		}, http.StatusCreated))
		got := decodeSuccess[playlistDetailData](t, client.json(http.MethodGet, "/api/v1/playlists/"+created.ID, nil, http.StatusOK))

		// Assert
		require.Equal(t, created.ID, added.ID)
		require.Equal(t, "Mix", added.Name)
		require.Equal(t, created.ID, got.ID)
		require.Equal(t, "Mix", got.Name)
		require.Equal(t, []playlistTrackData{{
			ID: track.ID, Title: "Song", Artist: "Artist", DurationSeconds: 1, State: "ready",
		}}, got.Tracks)
	})
}

func readyTrack(t *testing.T, client networkClient) trackData {
	t.Helper()
	created := decodeSuccess[trackData](t, client.json(http.MethodPost, "/api/v1/tracks", map[string]any{
		"title": "Song", "artist": "Artist", "duration_seconds": 42,
	}, http.StatusCreated))
	started := decodeSuccess[uploadData](t, client.json(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads", map[string]string{
		"filename": "song.wav",
	}, http.StatusCreated))
	put := client.put(started.UploadURL, validWAV())
	require.Equal(t, http.StatusCreated, put.StatusCode, readBody(t, put))
	confirmed := decodeSuccess[trackData](t, client.json(http.MethodPost, "/api/v1/tracks/"+created.ID+"/audio/uploads/"+started.FileID+"/confirm", nil, http.StatusOK))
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
