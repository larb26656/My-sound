package http

import "github.com/larb26656/My-sound/backend/internal/modules/collection/domain"

type createCollectionRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description *string     `json:"description" extensions:"x-nullable"`
	Type        domain.Type `json:"type" binding:"required"`
}

type addTrackRequest struct {
	TrackID string `json:"track_id" binding:"required"`
	// Collection the Track is expected to leave. Required to move a Track that belongs to another Collection.
	MoveFromCollectionID string `json:"move_from_collection_id"`
}
