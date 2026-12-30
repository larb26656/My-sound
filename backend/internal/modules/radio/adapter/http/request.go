package http

type createRadioStationRequest struct {
	Name      string `json:"name" binding:"required"`
	StreamURL string `json:"stream_url" binding:"required"`
}

type editRadioStationRequest struct {
	Name      string `json:"name" binding:"required"`
	StreamURL string `json:"stream_url" binding:"required"`
}
