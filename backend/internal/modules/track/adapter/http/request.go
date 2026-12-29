package http

type createRequest struct {
	Title           string  `json:"title" binding:"required"`
	Artist          string  `json:"artist" binding:"required"`
	CoverKey        *string `json:"cover_key"`
	AudioKey        string  `json:"audio_key"`
	DurationSeconds int     `json:"duration_seconds" binding:"gte=0"`
}

type editMetadataRequest struct {
	Title  string `json:"title" binding:"required"`
	Artist string `json:"artist" binding:"required"`
}

type startAudioUploadRequest struct {
	Filename string `json:"filename" binding:"required"`
}
