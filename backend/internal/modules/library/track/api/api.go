// Package api is Library's internal Track contract for Collection operations.
package api

import "context"

// CollectionTracks exposes Track data needed by Collection operations inside Library.
type CollectionTracks interface {
	// CollectionTracks returns the Tracks that exist among ids, keyed by ID.
	CollectionTracks(ctx context.Context, ids []string) (map[string]CollectionTrack, error)
}

// CollectionTrack is the Track information exposed to Collections.
type CollectionTrack struct {
	ID       string
	Title    string
	Artist   string
	CoverURL *string
	// DisplayCoverURL is the Track's own cover, else its Collection's.
	DisplayCoverURL *string
	DurationSeconds int
	State           string
}

// CollectionTrackReady is the State of a Track that can be played.
const CollectionTrackReady = "ready"
