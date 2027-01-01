package repository

import (
	"context"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
)

type Repository interface {
	Create(ctx context.Context, collection *model.Collection) error
	// UpdateDetails stores a Collection's name, description, type, and update time.
	UpdateDetails(ctx context.Context, collection *model.Collection) error
	// UpdateCover stores a Collection's cover File and update time.
	UpdateCover(ctx context.Context, collection *model.Collection) error
	// Delete removes a Collection and its Memberships, keeping the Tracks.
	Delete(ctx context.Context, id string) error
	GetByID(ctx context.Context, id string) (*model.Collection, error)
	// ListAll returns every Collection, newest first.
	ListAll(ctx context.Context) ([]*model.Collection, error)
	// List returns Collections newest first, using ID to break creation-time ties.
	List(ctx context.Context, position *CollectionListCursor, limit int) ([]*model.Collection, error)

	// UpdateMembershipPositions stores the manual positions of existing Memberships.
	UpdateMembershipPositions(ctx context.Context, memberships []model.Membership) error

	// ListMemberships returns a Collection's Memberships in manual order.
	ListMemberships(ctx context.Context, collectionID string) ([]model.Membership, error)
	// CollectionsOfTracks returns the Collection of each given Track, keyed by
	// Track ID. Tracks without a Collection are absent.
	CollectionsOfTracks(ctx context.Context, trackIDs []string) (map[string]*model.Collection, error)
	// RemoveMembership deletes a Track's Membership in the given Collection.
	RemoveMembership(ctx context.Context, collectionID, trackID string) error
	// AddMembership stores a Membership for a Track that has none.
	AddMembership(ctx context.Context, membership model.Membership) error
}
