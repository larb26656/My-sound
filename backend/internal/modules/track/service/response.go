package service

import (
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
	"github.com/larb26656/My-sound/backend/internal/modules/track/domain"
)

// TrackView is a Track together with data resolved from other modules.
type TrackView struct {
	Track *domain.Track
	// Collection is nil when the Track belongs to no Collection.
	Collection *trackapi.CollectionMembership
}
