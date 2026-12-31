package mcp_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestPlaylistToolOverHTTP(t *testing.T) {
	app := apptest.NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	trackID := uuid.NewString()
	_, err := app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'private',?,?,'[]',100,1,1)`, trackID, trackID, trackID)
	require.NoError(t, err)
	_, err = app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,'Song','Artist',?,120,'ready',1,1,?)`, trackID, trackID, trackID)
	require.NoError(t, err)
	request := func(path string, payload any, authenticated bool, status int) []byte {
		t.Helper()
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		req, err := http.NewRequest(http.MethodPost, server.URL+path, bytes.NewReader(raw))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if authenticated {
			req.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
		}
		resp, err := server.Client().Do(req)
		require.NoError(t, err)
		defer func() { require.NoError(t, resp.Body.Close()) }()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, status, resp.StatusCode, string(body))
		return body
	}
	var created struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(request("/api/v1/playlists", map[string]string{"name": "Mix"}, true, http.StatusCreated), &created))
	require.NotEmpty(t, created.Data.ID)
	call := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "add_track_to_playlist", "arguments": map[string]string{"playlist_id": created.Data.ID, "track_id": trackID}}}
	request("/mcp", call, false, http.StatusUnauthorized)
	var result struct {
		Result struct {
			IsError           bool `json:"isError"`
			StructuredContent struct {
				Added   bool   `json:"added"`
				TrackID string `json:"track_id"`
			} `json:"structuredContent"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(request("/mcp", call, true, http.StatusOK), &result))
	require.False(t, result.Result.IsError)
	require.True(t, result.Result.StructuredContent.Added)
	require.Equal(t, trackID, result.Result.StructuredContent.TrackID)
}
