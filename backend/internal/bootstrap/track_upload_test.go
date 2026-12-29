package bootstrap_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTrackAudioUpload(t *testing.T) {
	app := newTestApp(t, "test-secret")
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
	create := func() string {
		rec := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist","duration_seconds":42}`), true)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var response struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		return response.Data.ID
	}
	invalidTrack := create()
	invalidStart := request(http.MethodPost, "/api/v1/tracks/"+invalidTrack+"/audio/uploads", []byte(`{"filename":"bad.wav"}`), true)
	require.Equal(t, http.StatusCreated, invalidStart.Code)
	var invalid struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(invalidStart.Body.Bytes(), &invalid))
	invalidPut := request(http.MethodPut, invalid.Data.URL, []byte("not audio"), false)
	require.Equal(t, http.StatusCreated, invalidPut.Code)
	invalidConfirm := request(http.MethodPost, "/api/v1/tracks/"+invalidTrack+"/audio/uploads/"+invalid.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusBadRequest, invalidConfirm.Code)
	var rejectedState string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, invalid.Data.FileID).Scan(&rejectedState))
	require.Equal(t, "rejected", rejectedState)
	// A recognized but incomplete WAV must not make either record ready.
	brokenTrack := create()
	brokenStart := request(http.MethodPost, "/api/v1/tracks/"+brokenTrack+"/audio/uploads", []byte(`{"filename":"empty.wav"}`), true)
	require.Equal(t, http.StatusCreated, brokenStart.Code)
	var broken struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(brokenStart.Body.Bytes(), &broken))
	emptyWAV := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	require.Equal(t, http.StatusCreated, request(http.MethodPut, broken.Data.URL, emptyWAV, false).Code)
	brokenConfirm := request(http.MethodPost, "/api/v1/tracks/"+brokenTrack+"/audio/uploads/"+broken.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusBadRequest, brokenConfirm.Code, brokenConfirm.Body.String())
	var brokenState string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, broken.Data.FileID).Scan(&brokenState))
	require.Equal(t, "pending", brokenState)
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM tracks WHERE id = ?`, brokenTrack).Scan(&brokenState))
	require.Equal(t, "draft", brokenState)
	trackID, otherID := create(), create()
	audioPath := "/api/v1/tracks/" + trackID + "/audio"
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, audioPath, nil, false).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, audioPath, nil, true).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/api/v1/tracks/missing/audio", nil, true).Code)
	rec := request(http.MethodPost, "/api/v1/tracks/"+trackID+"/audio/uploads", []byte(`{"filename":"song.wav"}`), true)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var upload struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &upload))
	path := "/api/v1/tracks/" + trackID + "/audio/uploads/" + upload.Data.FileID + "/confirm"
	rec = request(http.MethodPost, path, nil, true)
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	rec = request(http.MethodPost, "/api/v1/tracks/"+otherID+"/audio/uploads/"+upload.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	rec = request(http.MethodPut, upload.Data.URL, wav, false)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	_, err := app.Pool.ExecContext(t.Context(), `CREATE TRIGGER fail_audio_attachment BEFORE UPDATE ON tracks BEGIN SELECT RAISE(ABORT, 'attachment failed'); END`)
	require.NoError(t, err)
	rec = request(http.MethodPost, path, nil, true)
	require.Equal(t, http.StatusInternalServerError, rec.Code, rec.Body.String())
	var state string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT state FROM files WHERE id = ?`, upload.Data.FileID).Scan(&state))
	require.Equal(t, "pending", state)
	_, err = app.Pool.ExecContext(t.Context(), `DROP TRIGGER fail_audio_attachment`)
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		rec = request(http.MethodPost, path, nil, true)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var track struct {
			Data struct {
				State    string `json:"state"`
				FileID   string `json:"audio_file_id"`
				Duration int    `json:"duration_seconds"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &track))
		require.Equal(t, "ready", track.Data.State)
		require.Equal(t, upload.Data.FileID, track.Data.FileID)
		require.Equal(t, 1, track.Data.Duration)
	}
	rec = request(http.MethodGet, audioPath, nil, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var audio struct {
		Data struct {
			URL       string    `json:"url"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &audio))
	require.NotEmpty(t, audio.Data.URL)
	require.True(t, audio.Data.ExpiresAt.After(time.Now()))
	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/"+upload.Data.FileID, nil, false).Code)
	rangeRequest := httptest.NewRequest(http.MethodGet, audio.Data.URL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
	require.Equal(t, "bytes 0-3/88244", rangeResponse.Header().Get("Content-Range"))
	require.Equal(t, "RIFF", rangeResponse.Body.String())
}
