package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
)

type playlistResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type detailResponse struct {
	playlistResponse
	Tracks []trackapi.PlaylistTrack `json:"tracks"`
}

func toResponse(p *domain.Playlist) playlistResponse {
	return playlistResponse{p.ID, p.Name, p.Description, p.CreatedAt, p.UpdatedAt}
}
