package service

import (
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
)

// View is a Collection with its resolved cover URL.
type View struct {
	Collection *model.Collection
	CoverURL   *string
}

// Detail is a Collection with its Tracks.
type Detail struct {
	Collection *model.Collection
	CoverURL   *string
	// TrackIDs is every member Track in manual order.
	TrackIDs []string
	Tracks   []MemberTrack
}

// MemberTrack joins a Membership with the Track it refers to.
type MemberTrack struct {
	Membership model.Membership
	Track      trackapi.CollectionTrack
}
