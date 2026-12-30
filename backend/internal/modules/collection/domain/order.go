package domain

import "github.com/larb26656/My-sound/backend/internal/platform/apperr"

// ReorderTracks arranges members in the manual order given by trackIDs, which
// must name each member exactly once. Added times are kept.
func (c *Collection) ReorderTracks(members []Membership, trackIDs []string) ([]Membership, error) {
	mismatch := apperr.ResourceConflict.New("Track order does not match collection")
	if len(trackIDs) != len(members) {
		return nil, mismatch
	}
	remaining := make(map[string]Membership, len(members))
	for _, member := range members {
		remaining[member.trackID] = member
	}
	reordered := make([]Membership, 0, len(trackIDs))
	for position, id := range trackIDs {
		member, ok := remaining[id]
		if !ok {
			return nil, mismatch
		}
		delete(remaining, id)
		member.position = position
		reordered = append(reordered, member)
	}
	return reordered, nil
}
