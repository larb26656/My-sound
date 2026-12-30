package http

import (
	"time"

	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/domain"
)

type playlistResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CoverURL    *string   `json:"cover_url" extensions:"x-nullable"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type detailResponse struct {
	playlistResponse
	Tracks []libraryapi.PlaylistTrack `json:"tracks"`
}

func toResponse(p *domain.Playlist, coverURL *string) playlistResponse {
	return playlistResponse{ID: p.ID, Name: p.Name, Description: p.Description, CoverURL: coverURL, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}
