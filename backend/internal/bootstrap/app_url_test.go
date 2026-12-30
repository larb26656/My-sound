package bootstrap_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAppURLMediaFlow(t *testing.T) {
	// Arrange
	app := newTestAppWithAppURL(t, "test-secret", "https://music.example.com/sound")
	defer app.Close()
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if authenticated {
			req.Header.Set("Authorization", "Bearer test-secret")
		}
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		app.Router.ServeHTTP(rec, req)
		return rec
	}

	created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist","duration_seconds":42}`), true)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var track struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))

	started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads", []byte(`{"filename":"song.wav"}`), true)
	require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
	var upload struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
	putURL, err := url.Parse(upload.Data.URL)
	require.NoError(t, err)
	require.Equal(t, "https://music.example.com/sound/media/"+upload.Data.FileID, putURL.Scheme+"://"+putURL.Host+putURL.Path)

	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	require.Equal(t, http.StatusCreated, request(http.MethodPut, "/media/"+upload.Data.FileID+"?"+putURL.RawQuery, wav, false).Code)
	confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads/"+upload.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())

	// Act
	audioRec := request(http.MethodGet, "/api/v1/tracks/"+track.Data.ID+"/audio", nil, true)

	// Assert
	require.Equal(t, http.StatusOK, audioRec.Code, audioRec.Body.String())
	var audio struct {
		Data struct {
			URL       string    `json:"url"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(audioRec.Body.Bytes(), &audio))
	require.True(t, audio.Data.ExpiresAt.After(time.Now()))
	readURL, err := url.Parse(audio.Data.URL)
	require.NoError(t, err)
	var objectKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&objectKey))
	require.Equal(t, "https://music.example.com/sound/media/private/"+objectKey, readURL.Scheme+"://"+readURL.Host+readURL.Path)
	require.NotEmpty(t, readURL.Query().Get("signature"))

	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/"+upload.Data.FileID, nil, false).Code)
	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/private/"+objectKey, nil, false).Code)
	rangeRequest := httptest.NewRequest(http.MethodGet, "/media/private/"+objectKey+"?"+readURL.RawQuery, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
	require.Equal(t, "RIFF", rangeResponse.Body.String())
	legacyRange := httptest.NewRequest(http.MethodGet, "/media/"+upload.Data.FileID+"?"+readURL.RawQuery, nil)
	legacyRange.Header.Set("Range", "bytes=0-3")
	legacyResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(legacyResponse, legacyRange)
	require.Equal(t, http.StatusPartialContent, legacyResponse.Code)
	require.True(t, strings.HasPrefix(audio.Data.URL, "https://music.example.com/sound/media/private/"))
}
