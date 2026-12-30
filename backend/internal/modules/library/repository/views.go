package repository

import (
	"context"

	trackdomain "github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	trackrepo "github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
)

// TrackCollection is the Collection a combined Track view belongs to.
type TrackCollection struct {
	ID          string
	Name        string
	Type        string
	CoverFileID *string
}

// TrackView is a Track together with its Collection, if any.
type TrackView struct {
	Track *trackdomain.Track
	// Collection is nil when the Track belongs to no Collection.
	Collection *TrackCollection
}

// TrackViews reads combined Track views from Library storage.
type TrackViews interface {
	GetByID(ctx context.Context, id string) (TrackView, error)
	// List returns Track views newest first, using ID to break creation-time ties.
	List(ctx context.Context, position *trackrepo.TrackListCursor, limit int) ([]TrackView, error)
	// ListByIDs returns the Track views that exist among ids, in no particular order.
	ListByIDs(ctx context.Context, ids []string) ([]TrackView, error)
}
