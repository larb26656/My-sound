package model

import "time"

// Type classifies a Collection as an Album or a Show.
type Type string

const (
	Album Type = "album"
	Show  Type = "show"
)

// Collection is an Album or Show that groups Tracks.
type Collection struct {
	ID          string
	Name        string
	Description *string
	Type        Type
	CoverFileID *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Membership places one Track in one Collection.
type Membership struct {
	TrackID      string
	CollectionID string
	Position     int
	AddedAt      time.Time
}
