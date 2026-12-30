package service

import "github.com/larb26656/My-sound/backend/internal/modules/collection/domain"

// CreateCollectionInput contains the information needed to create a Collection.
type CreateCollectionInput struct {
	Name        string
	Description *string
	Type        domain.Type
}

// EditCollectionInput changes a Collection's details. Unset values are kept.
type EditCollectionInput struct {
	CollectionID string
	Name         *string
	Type         *domain.Type
	// SetDescription applies Description, where nil clears it.
	SetDescription bool
	Description    *string
}

// AddTrackInput names a Track to place in a Collection.
type AddTrackInput struct {
	CollectionID string
	TrackID      string
	// MoveFromCollectionID authorizes moving the Track out of that Collection.
	MoveFromCollectionID string
}
