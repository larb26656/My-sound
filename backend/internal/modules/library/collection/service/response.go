package service

import (
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
)

// View is a Collection with its resolved cover URL.
type View struct {
	Collection *domain.Collection
	CoverURL   *string
}

// Detail is a Collection with its Tracks.
type Detail struct {
	Collection *domain.Collection
	CoverURL   *string
	Tracks     []MemberTrack
}

// MemberTrack joins a Membership with the Track it refers to.
type MemberTrack struct {
	Membership domain.Membership
	Track      trackapi.CollectionTrack
}
