package service

import (
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
)

// TrackView is a Track together with its Collection membership and display cover.
type TrackView struct {
	Track *domain.Track
	// Collection is nil when the Track belongs to no Collection.
	Collection *trackapi.CollectionMembership
	// DisplayCoverFileID is the Track's own cover File, else its Collection's.
	// It may belong to the Collection, so it is for display only.
	DisplayCoverFileID *string
}
