package model

import "time"

// RadioStation is a named live audio source saved by a user.
type RadioStation struct {
	ID          string
	Name        string
	StreamURL   string
	CreatedAt   time.Time
	CoverFileID *string
}
