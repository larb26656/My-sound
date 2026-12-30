package service

import "github.com/larb26656/My-sound/backend/internal/modules/collection/domain"

// CreateCollectionInput contains the information needed to create a Collection.
type CreateCollectionInput struct {
	Name        string
	Description *string
	Type        domain.Type
}

// AddTrackInput names a Track to place in a Collection.
type AddTrackInput struct {
	CollectionID string
	TrackID      string
	// MoveFromCollectionID authorizes moving the Track out of that Collection.
	MoveFromCollectionID string
}
