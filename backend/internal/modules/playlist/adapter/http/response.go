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
	CoverURL    *string   `json:"cover_url" extensions:"x-nullable"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type detailResponse struct {
	playlistResponse
	Tracks []trackapi.PlaylistTrack `json:"tracks"`
}

func toResponse(p *domain.Playlist) playlistResponse {
	var coverURL *string
	if p.CoverFileID != nil {
		url := "/media/" + *p.CoverFileID
		coverURL = &url
	}
	return playlistResponse{ID: p.ID, Name: p.Name, Description: p.Description, CoverURL: coverURL, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}
