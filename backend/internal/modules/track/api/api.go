package api

import "context"

// Tracks exposes track information needed by other modules.
type Tracks interface {
	DurationSeconds(ctx context.Context, id string) (int, error)
}

// PlaylistTracks exposes track data needed by playlists.
type PlaylistTracks interface {
	PlaylistTrack(ctx context.Context, id string) (PlaylistTrack, error)
}
type PlaylistTrack struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	// The Track's own cover.
	CoverURL *string `json:"cover_url" extensions:"x-nullable"`
	// The cover to show: the Track's own, else its Collection's.
	DisplayCoverURL *string `json:"display_cover_url" extensions:"x-nullable"`
	DurationSeconds int     `json:"duration_seconds"`
	State           string  `json:"state"`
}
