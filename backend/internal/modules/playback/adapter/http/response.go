package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playback/model"
)

type progressResponse struct {
	TrackID         string    `json:"trackId"`
	PositionSeconds int       `json:"positionSeconds"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

func toResponse(p *model.Progress) progressResponse {
	return progressResponse{TrackID: p.TrackID, PositionSeconds: p.PositionSeconds, UpdatedAt: p.UpdatedAt}
}
