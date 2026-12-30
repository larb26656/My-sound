package repository

import (
	"context"
)

// TrackViews reads combined Track views from Library storage.
type TrackViews interface {
	GetByID(ctx context.Context, id string) (TrackView, error)
	// List returns Track views newest first, using ID to break creation-time ties.
	List(ctx context.Context, position *TrackViewListCursor, limit int) ([]TrackView, error)
	// ListByIDs returns the Track views that exist among ids, in no particular order.
	ListByIDs(ctx context.Context, ids []string) ([]TrackView, error)
}
