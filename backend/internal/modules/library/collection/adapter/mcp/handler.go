package mcp

import (
	"context"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	collectionservice "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
)

type Handler struct{ collections *collectionservice.Service }

func NewHandler(svc *collectionservice.Service) *Handler { return &Handler{collections: svc} }

type collectionOutput struct {
	ID   string `json:"collection_id"`
	Name string `json:"name"`
	Type string `json:"type"`
}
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
	mcp.AddTool(s, &mcp.Tool{Name: "list_collections", Description: "List available Collections and their IDs.", InputSchema: &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{}}}, h.listCollections)
	mcp.AddTool(s, &mcp.Tool{Name: "add_track_to_collection", Description: "Add a ready Track to a Collection. To move a Track from another Collection, specify move_from_collection_id.", InputSchema: &jsonschema.Schema{Type: "object", Required: []string{"collection_id", "track_id"}, Properties: map[string]*jsonschema.Schema{"collection_id": {Type: "string"}, "track_id": {Type: "string"}, "move_from_collection_id": {Type: "string"}}}}, h.addTrackToCollection)
}

func (h *Handler) listCollections(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, []collectionOutput, error) {
	collections, err := h.collections.List(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := make([]collectionOutput, 0, len(collections))
	for _, collection := range collections {
		out = append(out, collectionOutput{ID: collection.ID(), Name: collection.Name(), Type: string(collection.Type())})
	}
	return nil, out, nil
}

func (h *Handler) addTrackToCollection(ctx context.Context, _ *mcp.CallToolRequest, in addCollectionInput) (*mcp.CallToolResult, addCollectionOutput, error) {
	_, err := h.collections.AddTrack(ctx, collectionservice.AddTrackInput{CollectionID: in.CollectionID, TrackID: in.TrackID, MoveFromCollectionID: in.MoveFromCollectionID})
	if err != nil {
		return nil, addCollectionOutput{}, err
	}
	return nil, addCollectionOutput{CollectionID: in.CollectionID, TrackID: in.TrackID, Added: true}, nil
}
