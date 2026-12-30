package repository

import (
	trackdomain "github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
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
