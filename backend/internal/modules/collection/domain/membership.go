package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
)

// Membership places one Track in one Collection.
type Membership struct {
	trackID      string
	collectionID string
	position     int
	addedAt      time.Time
}

// Admission describes a Track that is to enter a Collection.
type Admission struct {
	TrackID string
	Ready   bool
	// Current is the Collection the Track belongs to, or nil.
	Current *Collection
	// MoveFromID is the Collection the caller expects the Track to leave.
	MoveFromID string
}

// AdmitTrack creates the Membership that appends a ready Track after members.
// A Track in another Collection enters only through an explicit move from it.
func (c *Collection) AdmitTrack(a Admission, members []Membership, now time.Time) (Membership, error) {
	if !a.Ready {
		return Membership{}, apperr.ResourceConflict.New("Track is not ready")
	}
	switch {
	case a.Current == nil:
		if a.MoveFromID != "" {
			return Membership{}, apperr.ResourceConflict.New("Track no longer belongs to that collection")
		}
	case a.Current.id == c.id:
		return Membership{}, apperr.ResourceConflict.New("Track is already in this collection")
	case a.Current.id != a.MoveFromID:
		return Membership{}, trackInAnotherCollection(a.Current)
	}
	position := 0
	for _, member := range members {
		position = max(position, member.position+1)
	}
	return Membership{trackID: a.TrackID, collectionID: c.id, position: position, addedAt: now.UTC()}, nil
}

// StoredMembership is the persisted state of a Membership.
type StoredMembership struct {
	TrackID, CollectionID string
	Position              int
	AddedAt               time.Time
}

// RestoreMembership reconstructs a persisted Membership.
func RestoreMembership(stored StoredMembership) (Membership, error) {
	if strings.TrimSpace(stored.TrackID) == "" || strings.TrimSpace(stored.CollectionID) == "" {
		return Membership{}, fmt.Errorf("invalid membership identity")
	}
	if stored.Position < 0 {
		return Membership{}, fmt.Errorf("invalid membership position %d", stored.Position)
	}
	return Membership{trackID: stored.TrackID, collectionID: stored.CollectionID, position: stored.Position, addedAt: stored.AddedAt.UTC()}, nil
}

func (m Membership) TrackID() string      { return m.trackID }
func (m Membership) CollectionID() string { return m.collectionID }

// Position is the Track's place in the Collection's manual order.
func (m Membership) Position() int { return m.position }

// AddedAt is when the Track most recently entered the Collection.
func (m Membership) AddedAt() time.Time { return m.addedAt }
