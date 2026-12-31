package http_test

import (
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestTrackFileUploadAndRead(t *testing.T) {
	c := newRadioClient(t)
	var track struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	c.json(http.MethodPost, "/api/v1/tracks", c.token, map[string]any{"title": "Song", "artist": "Artist", "duration_seconds": 42}, http.StatusCreated, &track)
	path := "/api/v1/tracks/" + track.Data.ID + "/audio/uploads"
	var upload struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	c.json(http.MethodPost, path, c.token, map[string]string{"filename": "song.wav"}, http.StatusCreated, &upload)
	require.NotEmpty(t, upload.Data.FileID)
	c.request(http.MethodPut, upload.Data.URL, "", testkit.ValidWAV(), http.StatusCreated)
	c.json(http.MethodPost, path+"/"+upload.Data.FileID+"/confirm", c.token, nil, http.StatusOK, nil)
	c.json(http.MethodPost, path+"/"+upload.Data.FileID+"/confirm", c.token, nil, http.StatusOK, nil)
	var read struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	c.json(http.MethodGet, "/api/v1/tracks/"+track.Data.ID+"/audio", c.token, nil, http.StatusOK, &read)
	parsed, err := url.Parse(read.Data.URL)
	require.NoError(t, err)
	require.NotEmpty(t, parsed.Query().Get("signature"))
	c.request(http.MethodGet, parsed.Path, "", nil, http.StatusForbidden)
	req, err := http.NewRequest(http.MethodGet, c.server.URL+read.Data.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Range", "bytes=0-3")
	resp, err := c.server.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusPartialContent, resp.StatusCode)
	require.Equal(t, "RIFF", string(body))
}
