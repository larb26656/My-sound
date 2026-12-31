package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type bearerTransport struct {
	key  string
	base http.RoundTripper
}

func (b bearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+b.key)
	return b.base.RoundTrip(req)
}

func TestTrackUploadOverMCP(t *testing.T) {
	app := apptest.NewApp(t)
	server := httptest.NewServer(app.Router)
	t.Cleanup(server.Close)
	denied, err := http.Post(server.URL+"/mcp", "application/json", bytes.NewBufferString(`{}`))
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, denied.StatusCode)
	require.NoError(t, denied.Body.Close())
	client := mcp.NewClient(&mcp.Implementation{Name: "track-e2e", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: bearerTransport{key: app.Config.APIKey, base: http.DefaultTransport}}, DisableStandaloneSSE: true}
	ctx := context.Background()
	session, err := client.Connect(ctx, transport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close()) })
	call := func(name string, args map[string]string) map[string]any {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		require.False(t, result.IsError)
		content, ok := result.StructuredContent.(map[string]any)
		require.True(t, ok)
		return content
	}
	track := call("create_track", map[string]string{"title": "Song", "artist": "Artist"})
	require.Equal(t, "draft", track["state"])
	id := track["track_id"].(string)
	upload := call("start_track_audio_upload", map[string]string{"track_id": id, "filename": "song.wav"})
	target, err := url.Parse(upload["upload_url"].(string))
	require.NoError(t, err)
	base, err := url.Parse(server.URL)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPut, base.ResolveReference(target).String(), bytes.NewReader(testkit.ValidWAV()))
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode)
	require.NoError(t, response.Body.Close())
	result := call("confirm_track_audio_upload", map[string]string{"track_id": id, "file_id": upload["file_id"].(string)})
	require.Equal(t, "ready", result["state"])
	require.Equal(t, "1", result["duration_seconds"].(json.Number).String())
	// Collections are created over HTTP; membership is managed through MCP.
	create := func(name string) string {
		t.Helper()
		req, err := http.NewRequest(http.MethodPost, server.URL+"/api/v1/collections", bytes.NewBufferString(`{"name":"`+name+`","type":"album"}`))
		require.NoError(t, err)
		req.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
		req.Header.Set("Content-Type", "application/json")
		response, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, response.StatusCode)
		data := apptest.DecodeNetworkSuccess[struct {
			ID string `json:"id"`
		}](t, response)
		return data.ID
	}
	first, second := create("First"), create("Second")
	added := call("add_track_to_collection", map[string]string{"collection_id": first, "track_id": id})
	require.Equal(t, true, added["added"])
	conflict, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "add_track_to_collection", Arguments: map[string]string{"collection_id": second, "track_id": id}})
	require.NoError(t, err)
	require.True(t, conflict.IsError)
	moved := call("add_track_to_collection", map[string]string{"collection_id": second, "track_id": id, "move_from_collection_id": first})
	require.Equal(t, second, moved["collection_id"])
	listed, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "list_collections", Arguments: map[string]string{}})
	require.NoError(t, err)
	require.False(t, listed.IsError)
}
