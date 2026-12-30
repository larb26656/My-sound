package http

import (
	"encoding/json"

	"github.com/larb26656/My-sound/backend/internal/modules/collection/domain"
)

type createCollectionRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description *string     `json:"description" extensions:"x-nullable"`
	Type        domain.Type `json:"type" binding:"required"`
}

type editCollectionRequest struct {
	Name *string `json:"name"`
	// Null or a blank string clears the description. Omit to keep it.
	Description json.RawMessage `json:"description" swaggertype:"string" extensions:"x-nullable"`
	Type        *domain.Type    `json:"type"`
}

type addTrackRequest struct {
	TrackID string `json:"track_id" binding:"required"`
	// Collection the Track is expected to leave. Required to move a Track that belongs to another Collection.
	MoveFromCollectionID string `json:"move_from_collection_id"`
}
