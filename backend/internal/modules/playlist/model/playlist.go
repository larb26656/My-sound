package model

import "time"

type Playlist struct {
	ID          string
	Name        string
	Description *string
	CoverFileID *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	TrackIDs    []string
}
