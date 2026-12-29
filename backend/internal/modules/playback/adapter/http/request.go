package http

type saveProgressRequest struct {
	PositionSeconds *int `json:"positionSeconds" binding:"required,gte=0"`
}
