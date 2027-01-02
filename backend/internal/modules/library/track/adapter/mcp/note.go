package mcp

import (
	"context"

	trackservice "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type noteIDInput struct {
	TrackID string `json:"track_id" jsonschema:"The track ID"`
}
type noteInput struct {
	TrackID string `json:"track_id" jsonschema:"The track ID"`
	Content string `json:"content" jsonschema:"The complete Markdown note"`
}

func (h *Handler) getNote(ctx context.Context, _ *mcp.CallToolRequest, in noteIDInput) (*mcp.CallToolResult, trackservice.Note, error) {
	note, err := h.tracks.GetNote(ctx, in.TrackID)
	return nil, note, err
}

func (h *Handler) putNote(ctx context.Context, _ *mcp.CallToolRequest, in noteInput) (*mcp.CallToolResult, trackservice.Note, error) {
	note, err := h.tracks.PutNote(ctx, in.TrackID, in.Content)
	return nil, note, err
}
