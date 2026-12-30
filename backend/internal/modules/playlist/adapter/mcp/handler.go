package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	playlistservice "github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
)

type Handler struct{ playlists *playlistservice.Service }

func NewHandler(svc *playlistservice.Service) *Handler { return &Handler{playlists: svc} }

type playlistOutput struct {
	ID   string `json:"playlist_id"`
	Name string `json:"name"`
}
type addInput struct {
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
}
type addOutput struct {
	PlaylistID string `json:"playlist_id"`
	TrackID    string `json:"track_id"`
	Added      bool   `json:"added"`
}

func (h *Handler) RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "list_playlists", Description: "List available Playlists and their IDs.", InputSchema: &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}}}, h.listPlaylists)
	mcp.AddTool(s, &mcp.Tool{Name: "add_track_to_playlist", Description: "Add a ready Track to a Playlist.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"playlist_id", "track_id"}, Properties: map[string]*jsonschema.Schema{"playlist_id": {Type: "string"}, "track_id": {Type: "string"}}}}, h.addTrack)
}

func (h *Handler) listPlaylists(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, []playlistOutput, error) {
	ps, err := h.playlists.List(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]playlistOutput, 0, len(ps))
	for _, p := range ps {
		out = append(out, playlistOutput{ID: p.ID, Name: p.Name})
	}
	return nil, out, nil
}

func (h *Handler) addTrack(ctx context.Context, _ *mcp.CallToolRequest, in addInput) (*mcp.CallToolResult, addOutput, error) {
	_, err := h.playlists.Add(ctx, in.PlaylistID, in.TrackID)
	if err != nil {
		return nil, addOutput{}, err
	}
	return nil, addOutput{PlaylistID: in.PlaylistID, TrackID: in.TrackID, Added: true}, nil
}
