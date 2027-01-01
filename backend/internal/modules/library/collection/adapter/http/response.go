package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
)

type collectionResponse struct {
	ID          string     `json:"id" binding:"required"`
	Name        string     `json:"name" binding:"required"`
	Description *string    `json:"description" binding:"required" extensions:"x-nullable"`
	Type        model.Type `json:"type" binding:"required"`
	CoverURL    *string    `json:"cover_url" binding:"required" extensions:"x-nullable"`
	CreatedAt   time.Time  `json:"created_at" binding:"required"`
	UpdatedAt   time.Time  `json:"updated_at" binding:"required"`
}

func toResponse(v service.View) collectionResponse {
	c := v.Collection
	return collectionResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		Type:        c.Type,
		CoverURL:    v.CoverURL,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

type coverUploadResponse struct {
	FileID    string    `json:"file_id" binding:"required"`
	UploadURL string    `json:"upload_url" binding:"required"`
	ExpiresAt time.Time `json:"expires_at" binding:"required"`
}

type collectionDetailResponse struct {
	collectionResponse
	TrackIDs []string                  `json:"track_ids" binding:"required"`
	Tracks   []collectionTrackResponse `json:"tracks" binding:"required"`
}

type collectionTrackResponse struct {
	ID     string `json:"id" binding:"required"`
	Title  string `json:"title" binding:"required"`
	Artist string `json:"artist" binding:"required"`
	// The Track's own cover.
	CoverURL *string `json:"cover_url" binding:"required" extensions:"x-nullable"`
	// The cover to show: the Track's own, else its Collection's.
	DisplayCoverURL *string `json:"display_cover_url" binding:"required" extensions:"x-nullable"`
	DurationSeconds int     `json:"duration_seconds" binding:"required"`
	State           string  `json:"state" binding:"required" enums:"draft,ready"`
	// Position in the manual order, starting at 0. Gaps can remain after removals.
	Position int `json:"position" binding:"required"`
	// AddedAt is when the Track most recently entered this Collection.
	AddedAt time.Time `json:"added_at" binding:"required"`
}

func toDetailResponse(d *service.Detail) collectionDetailResponse {
	tracks := make([]collectionTrackResponse, 0, len(d.Tracks))
	for _, t := range d.Tracks {
		tracks = append(tracks, toTrackResponse(t))
	}
	trackIDs := d.TrackIDs
	if trackIDs == nil {
		trackIDs = []string{}
	}
	return collectionDetailResponse{collectionResponse: toResponse(service.View{Collection: d.Collection, CoverURL: d.CoverURL}), TrackIDs: trackIDs, Tracks: tracks}
}

func toTrackResponse(t service.MemberTrack) collectionTrackResponse {
	return collectionTrackResponse{
		ID:              t.Track.ID,
		Title:           t.Track.Title,
		Artist:          t.Track.Artist,
		CoverURL:        t.Track.CoverURL,
		DisplayCoverURL: t.Track.DisplayCoverURL,
		DurationSeconds: t.Track.DurationSeconds,
		State:           t.Track.State,
		Position:        t.Membership.Position,
		AddedAt:         t.Membership.AddedAt,
	}
}
