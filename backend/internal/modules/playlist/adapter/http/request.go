package http

import "encoding/json"

type playlistRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
}
type addTrackRequest struct {
	TrackID string `json:"track_id" binding:"required"`
}
type orderRequest struct {
	TrackIDs *[]string `json:"track_ids" binding:"required"`
}

type editRequest struct {
	Name        *string         `json:"name"`
	Description json.RawMessage `json:"description" swaggertype:"string"`
}
