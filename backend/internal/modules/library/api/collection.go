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

// CollectionMemberships is the Library-internal lookup Track views use to
// resolve Collection membership. Later tickets replace this with a combined
// Track view read. Implementations must not call back into Track reads that
// resolve membership.
type CollectionMemberships interface {
	// MembershipsForTracks returns memberships keyed by Track ID. Tracks
	// without a Collection are absent.
	MembershipsForTracks(ctx context.Context, trackIDs []string) (map[string]CollectionMembership, error)
}

// CollectionMembership describes the Collection a Track belongs to.
type CollectionMembership struct {
	CollectionID string
	Name         string
	Type         string
	// CoverFileID is the Collection's cover File, or nil.
	CoverFileID *string
}
