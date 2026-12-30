package service

import (
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/sort"
)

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

// ReorderTracksInput gives the complete manual order of a Collection's Tracks.
type ReorderTracksInput struct {
	CollectionID string
	TrackIDs     []string
}

// TrackSort orders a Collection's Tracks for display, by title, then added
// time, then duration. The zero value keeps the manual order.
type TrackSort struct {
	TitleSort    sort.Direction
	AddedAtSort  sort.Direction
	DurationSort sort.Direction
}
