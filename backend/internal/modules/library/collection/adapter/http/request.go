package http

import (
	"encoding/json"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/platform/sort"
)

type createCollectionRequest struct {
	Name        string     `json:"name" binding:"required"`
	Description *string    `json:"description" extensions:"x-nullable"`
	Type        model.Type `json:"type" binding:"required"`
}

type editCollectionRequest struct {
	Name *string `json:"name"`
	// Null or a blank string clears the description. Omit to keep it.
	Description json.RawMessage `json:"description" swaggertype:"string" extensions:"x-nullable"`
	Type        *model.Type     `json:"type"`
}

type addTrackRequest struct {
	TrackID string `json:"track_id" binding:"required"`
	// Collection the Track is expected to leave. Required to move a Track that belongs to another Collection.
	MoveFromCollectionID string `json:"move_from_collection_id"`
}

type reorderTracksRequest struct {
	// Every Track ID in the Collection, in the desired manual order.
	TrackIDs *[]string `json:"track_ids" binding:"required"`
}

type trackSortQuery struct {
	TitleSort    sort.Direction `form:"titleSort"`
	AddedAtSort  sort.Direction `form:"addedAtSort"`
	DurationSort sort.Direction `form:"durationSort"`
}

type collectionDetailQuery struct {
	trackSortQuery
	Cursor   string `form:"cursor"`
	PageSize int    `form:"pageSize" binding:"min=1,max=100"`
}

type coverUploadRequest struct {
	Filename string `json:"filename" binding:"required"`
}
