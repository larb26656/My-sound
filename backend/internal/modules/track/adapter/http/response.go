package http

import (
	"time"

	"github.com/larb26656/plot/backend/internal/modules/track/domain"
)

type trackResponse struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Artist          string       `json:"artist"`
	CoverKey        *string      `json:"cover_key"`
	AudioKey        string       `json:"audio_key"`
	DurationSeconds int          `json:"duration_seconds"`
	State           domain.State `json:"state"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

func toResponse(t *domain.Track) trackResponse {
	return trackResponse{ID: t.ID, Title: t.Title, Artist: t.Artist, CoverKey: t.CoverKey, AudioKey: t.AudioKey, DurationSeconds: t.DurationSeconds, State: t.State, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt}
}
