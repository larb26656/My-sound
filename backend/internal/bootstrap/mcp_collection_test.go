package bootstrap_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMCPAddTrackToCollection(t *testing.T) {
	t.Run("AddsAndMovesReadyTrack", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track := f.collection("First"), f.collection("Second"), f.track("Opening")
		call := func(args map[string]string) bool {
			t.Helper()
			body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "add_track_to_collection", "arguments": args}})
			require.NoError(t, err)
			req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json, text/event-stream")
			rec := httptest.NewRecorder()
			f.api.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var response struct {
				Result struct {
					IsError           bool           `json:"isError"`
					StructuredContent map[string]any `json:"structuredContent"`
				} `json:"result"`
				Error any `json:"error"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
			require.Nil(t, response.Error)
			if !response.Result.IsError {
				require.Equal(t, true, response.Result.StructuredContent["added"])
			}
			return response.Result.IsError
		}
		// Act and assert
		require.False(t, call(map[string]string{"collection_id": from.ID, "track_id": track}))
		require.Equal(t, []string{track}, f.memberIDs(from.ID))
		require.True(t, call(map[string]string{"collection_id": to.ID, "track_id": track}))
		require.Equal(t, []string{track}, f.memberIDs(from.ID))
		require.False(t, call(map[string]string{"collection_id": to.ID, "track_id": track, "move_from_collection_id": from.ID}))
		require.Empty(t, f.memberIDs(from.ID))
		require.Equal(t, []string{track}, f.memberIDs(to.ID))
	})
}

func TestMCPToolsRegistered(t *testing.T) {
	// Arrange
	f := newMembershipFixture(t)
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	rec := httptest.NewRecorder()

	// Act
	f.api.ServeHTTP(rec, req)

	// Assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var response struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
	var names []string
	for _, tool := range response.Result.Tools {
		names = append(names, tool.Name)
	}
	require.ElementsMatch(t, []string{"create_track", "start_track_audio_upload", "confirm_track_audio_upload", "list_playlists", "add_track_to_playlist", "add_track_to_collection"}, names)
}
