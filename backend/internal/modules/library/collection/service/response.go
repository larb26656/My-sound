package service

import (
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
)

// Detail is a Collection with its Tracks.
type Detail struct {
	Collection *domain.Collection
	Tracks     []MemberTrack
}

// MemberTrack joins a Membership with the Track it refers to.
type MemberTrack struct {
	Membership domain.Membership
	Track      trackapi.CollectionTrack
}
