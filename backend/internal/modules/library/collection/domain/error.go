package domain

import "github.com/larb26656/My-sound/backend/internal/platform/apperr"

// ErrTrackInAnotherCollection rejects adding a Track that belongs elsewhere
// without an explicit move from its current Collection.
var ErrTrackInAnotherCollection = apperr.Definition{Kind: apperr.KindConflict, Code: "TRACK_IN_ANOTHER_COLLECTION"}

type currentCollectionDetail struct {
	Collection struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type Type   `json:"type"`
	} `json:"collection"`
}

func trackInAnotherCollection(current *Collection) error {
	var detail currentCollectionDetail
	detail.Collection.ID, detail.Collection.Name, detail.Collection.Type = current.id, current.name, current.kind
	return ErrTrackInAnotherCollection.New("Track belongs to another collection").WithDetail(detail)
}
