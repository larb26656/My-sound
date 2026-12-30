package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	collectionservice "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
)

type Handler struct{ collections *collectionservice.Service }

func NewHandler(svc *collectionservice.Service) *Handler { return &Handler{collections: svc} }

type addCollectionInput struct {
	CollectionID         string `json:"collection_id"`
	TrackID              string `json:"track_id"`
	MoveFromCollectionID string `json:"move_from_collection_id,omitempty"`
}
type addCollectionOutput struct {
	CollectionID string `json:"collection_id"`
	TrackID      string `json:"track_id"`
	Added        bool   `json:"added"`
}

func (h *Handler) RegisterTools(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{Name: "add_track_to_collection", Description: "Add a ready Track to a Collection. To move a Track from another Collection, specify move_from_collection_id.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"collection_id", "track_id"}, Properties: map[string]*jsonschema.Schema{"collection_id": {Type: "string"}, "track_id": {Type: "string"}, "move_from_collection_id": {Type: "string"}}}}, h.addTrackToCollection)
}

func (h *Handler) addTrackToCollection(ctx context.Context, _ *mcp.CallToolRequest, in addCollectionInput) (*mcp.CallToolResult, addCollectionOutput, error) {
	_, err := h.collections.AddTrack(ctx, collectionservice.AddTrackInput{CollectionID: in.CollectionID, TrackID: in.TrackID, MoveFromCollectionID: in.MoveFromCollectionID})
	if err != nil {
		return nil, addCollectionOutput{}, err
	}
	return nil, addCollectionOutput{CollectionID: in.CollectionID, TrackID: in.TrackID, Added: true}, nil
}
