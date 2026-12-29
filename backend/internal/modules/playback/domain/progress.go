package domain

import "time"

type Progress struct {
	trackID         string
	positionSeconds int
	updatedAt       time.Time
}

func NewProgress(trackID string, positionSeconds int, updatedAt time.Time) *Progress {
	return &Progress{trackID: trackID, positionSeconds: positionSeconds, updatedAt: updatedAt.UTC()}
}
func (p *Progress) TrackID() string      { return p.trackID }
func (p *Progress) PositionSeconds() int { return p.positionSeconds }
func (p *Progress) UpdatedAt() time.Time { return p.updatedAt }
