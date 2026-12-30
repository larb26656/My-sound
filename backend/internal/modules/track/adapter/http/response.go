package http

import (
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/track/service"
)

type trackResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	// The Track's own cover.
	CoverURL *string `json:"cover_url" extensions:"x-nullable"`
	// The cover to show: the Track's own, else its Collection's.
	DisplayCoverURL *string                  `json:"display_cover_url" extensions:"x-nullable"`
	AudioFileID     *string                  `json:"audio_file_id"`
	AudioKey        string                   `json:"audio_key"`
	DurationSeconds int                      `json:"duration_seconds"`
	State           domain.State             `json:"state"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
	Collection      *trackCollectionResponse `json:"collection" extensions:"x-nullable"`
}

type trackCollectionResponse struct {
	ID   string `json:"id" binding:"required"`
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required" enums:"album,show"`
}

func toResponse(v service.TrackView) trackResponse {
	t := v.Track
	var collection *trackCollectionResponse
	if v.Collection != nil {
		collection = &trackCollectionResponse{ID: v.Collection.CollectionID, Name: v.Collection.Name, Type: v.Collection.Type}
	}
	return trackResponse{ID: t.ID(), Title: t.Title(), Artist: t.Artist(), CoverURL: coverURL(t.CoverFileID()), DisplayCoverURL: coverURL(v.DisplayCoverFileID), AudioKey: t.AudioKey(), AudioFileID: t.AudioFileID(), DurationSeconds: t.DurationSeconds(), State: t.State(), CreatedAt: t.CreatedAt(), UpdatedAt: t.UpdatedAt(), Collection: collection}
}

func coverURL(fileID *string) *string {
	if fileID == nil {
		return nil
	}
	url := "/media/" + *fileID
	return &url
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
