package model

import "time"

type Progress struct {
	TrackID         string
	PositionSeconds int
	UpdatedAt       time.Time
}
