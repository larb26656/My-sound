package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
)

// The validate tags only mark these always-present fields as required in OpenAPI.
type radioStationResponse struct {
	ID        string    `json:"id" validate:"required"`
	Name      string    `json:"name" validate:"required"`
	StreamURL string    `json:"stream_url" validate:"required"`
	CreatedAt time.Time `json:"created_at" validate:"required"`
	CoverURL  *string   `json:"cover_url" extensions:"x-nullable"`
}

func toResponse(s *domain.RadioStation, coverURL *string) radioStationResponse {
	return radioStationResponse{ID: s.ID(), Name: s.Name(), StreamURL: s.StreamURL(), CreatedAt: s.CreatedAt(), CoverURL: coverURL}
}
