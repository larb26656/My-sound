package bootstrap_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlaybackProgress(t *testing.T) {
	app := newTestApp(t, "test-secret")
	defer app.Close()
	request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.Header.Set("Authorization", "Bearer test-secret")
		}
		rec := httptest.NewRecorder()
		app.Router.ServeHTTP(rec, req)
		return rec
	}
	rec := request(http.MethodPost, "/api/v1/tracks", `{"title":"Song","artist":"Artist","duration_seconds":180}`, true)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	path := "/api/v1/tracks/" + created.Data.ID + "/progress"
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, path, "", false).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, path, "", true).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodPut, "/api/v1/tracks/missing/progress", `{"positionSeconds":1}`, true).Code)
	for _, body := range []string{`{}`, `{"positionSeconds":null}`, `{"positionSeconds":-1}`, `{"positionSeconds":181}`, `{"positionSeconds":1.5}`} {
		rec = request(http.MethodPut, path, body, true)
		require.Equal(t, http.StatusBadRequest, rec.Code, body+rec.Body.String())
	}
	for _, body := range []string{`{"positionSeconds":125}`, `{"positionSeconds":0}`, `{"positionSeconds":180}`, `{"positionSeconds":42}`} {
		rec = request(http.MethodPut, path, body, true)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	rec = request(http.MethodGet, path, "", true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var result struct {
		Data struct {
			TrackID         string `json:"trackId"`
			PositionSeconds int    `json:"positionSeconds"`
			UpdatedAt       string `json:"updatedAt"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Equal(t, created.Data.ID, result.Data.TrackID)
	require.Equal(t, 42, result.Data.PositionSeconds)
	require.NotEmpty(t, result.Data.UpdatedAt)
	_, err := app.Pool.Exec(`DELETE FROM tracks WHERE id = ?`, created.Data.ID)
	require.NoError(t, err)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, path, "", true).Code)
}
