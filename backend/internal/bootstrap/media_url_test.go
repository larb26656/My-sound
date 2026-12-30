package bootstrap_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPathBasedMediaURLs(t *testing.T) {
	// Arrange
	app := newTestApp(t, "test-secret")
	defer app.Close()
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if authenticated {
			req.Header.Set("Authorization", "Bearer test-secret")
		}
		if method == http.MethodPost && authenticated {
			req.Header.Set("Content-Type", "application/json")
		}
		app.Router.ServeHTTP(rec, req)
		return rec
	}

	created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist"}`), true)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var track struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))

	image, err := base64.StdEncoding.DecodeString(coverWebP)
	require.NoError(t, err)
	startCover := func() (fileID, uploadURL string) {
		t.Helper()
		started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads", []byte(`{"filename":"cover.webp"}`), true)
		require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
		var upload struct {
			Data struct {
				FileID string `json:"file_id"`
				URL    string `json:"upload_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
		require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, image, false).Code)
		return upload.Data.FileID, upload.Data.URL
	}

	firstID, _ := startCover()
	var pendingKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&pendingKey))
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/public/"+pendingKey+".webp", nil, false).Code)

	// Act
	confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads/"+firstID+"/confirm", nil, true)

	// Assert
	require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())
	var confirmed struct {
		Data struct {
			CoverURL *string `json:"cover_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(confirm.Body.Bytes(), &confirmed))
	var objectKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&objectKey))
	require.NotNil(t, confirmed.Data.CoverURL)
	require.Equal(t, "/media/public/"+objectKey, *confirmed.Data.CoverURL)

	served := request(http.MethodGet, *confirmed.Data.CoverURL, nil, false)
	require.Equal(t, http.StatusOK, served.Code)
	require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+firstID, nil, false).Code)

	rangeRequest := httptest.NewRequest(http.MethodGet, *confirmed.Data.CoverURL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)

	secondID, _ := startCover()
	require.Equal(t, http.StatusOK, request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads/"+secondID+"/confirm", nil, true).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, *confirmed.Data.CoverURL, nil, false).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+firstID, nil, false).Code)
}
