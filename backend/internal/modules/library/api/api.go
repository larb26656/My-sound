// Package api is the Library module contract for other modules.
package api

import "context"

// Tracks exposes Track information needed by other modules.
type Tracks interface {
	DurationSeconds(ctx context.Context, id string) (int, error)
}

//go:generate go run go.uber.org/mock/mockgen@v0.6.0 -destination=mocks/mock_playlist_tracks.go -package=mocks . PlaylistTracks

// PlaylistTracks exposes Track data needed by playlists.
type PlaylistTracks interface {
	// PlaylistTracks returns the Tracks in the order of ids. It fails with
	// NOT_FOUND when any of them does not exist.
	PlaylistTracks(ctx context.Context, ids []string) ([]PlaylistTrack, error)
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
	// Collection is the Track's Album or Show, or null when it has none.
	Collection *PlaylistTrackCollection `json:"collection" extensions:"x-nullable"`
}

// PlaylistTrackCollection is the Collection a Playlist Track belongs to.
type PlaylistTrackCollection struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}
