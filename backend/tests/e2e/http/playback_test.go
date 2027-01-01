package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestPlaybackProgressAuthenticatedHTTP(t *testing.T) {
	app := apptest.NewApp(t)
	_, err := app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,state,created_at,confirmation_deadline) VALUES('audio','track-audio','audio','audio.mp3','[]',100,'ready',1,2)`)
	require.NoError(t, err)
	_, err = app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,audio_file_id,duration_seconds,state,created_at,updated_at) VALUES('track','Track','Artist','audio','audio',180,'ready',1,1)`)
	require.NoError(t, err)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	c := &radioClient{t: t, server: server, token: app.Config.APIKey}
	path := "/api/v1/tracks/track/progress"
	c.json(http.MethodGet, path, "", nil, http.StatusUnauthorized, nil)
	c.json(http.MethodPut, path, c.token, map[string]int{"positionSeconds": 42}, http.StatusOK, nil)
	var result struct {
		Data struct {
			TrackID         string    `json:"trackId"`
			PositionSeconds int       `json:"positionSeconds"`
			UpdatedAt       time.Time `json:"updatedAt"`
		} `json:"data"`
	}
	c.json(http.MethodGet, path, c.token, nil, http.StatusOK, &result)
	require.Equal(t, "track", result.Data.TrackID)
	require.Equal(t, 42, result.Data.PositionSeconds)
	require.False(t, result.Data.UpdatedAt.IsZero())
	c.json(http.MethodGet, "/api/v1/playback", c.token, nil, http.StatusOK, &result)
	require.Equal(t, "track", result.Data.TrackID)
	c.json(http.MethodDelete, path, c.token, nil, http.StatusNoContent, nil)
	c.json(http.MethodGet, "/api/v1/playback", c.token, nil, http.StatusNotFound, nil)
}
