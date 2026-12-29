package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/track/domain"
)

type trackResponse struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Artist          string       `json:"artist"`
	CoverURL        *string      `json:"cover_url" extensions:"x-nullable"`
	AudioFileID     *string      `json:"audio_file_id"`
	AudioKey        string       `json:"audio_key"`
	DurationSeconds int          `json:"duration_seconds"`
	State           domain.State `json:"state"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

func toResponse(t *domain.Track) trackResponse {
	var coverURL *string
	if id := t.CoverFileID(); id != nil {
		url := "/media/" + *id
		coverURL = &url
	}
	return trackResponse{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL, AudioKey: t.AudioKey(), AudioFileID: t.AudioFileID(), DurationSeconds: t.DurationSeconds(), State: t.State(), CreatedAt: t.CreatedAt(), UpdatedAt: t.UpdatedAt()}
}

type uploadResponse struct {
	FileID    string    `json:"file_id"`
	UploadURL string    `json:"upload_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type audioResponse struct {
	URL       string     `json:"url"`
	ExpiresAt *time.Time `json:"expires_at"`
}
