package service

import (
	"fmt"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
)

type playlistTrackCursor struct {
	Version int    `json:"version"`
	AfterID string `json:"afterId"`
}

func pageStart(ids []string, token string) (int, error) {
	if token == "" {
		return 0, nil
	}
	var decoded playlistTrackCursor
	if err := cursor.Decode(token, &decoded); err != nil || decoded.Version != 1 {
		return 0, apperr.InvalidInput.New("Invalid cursor")
	}
	if decoded.AfterID == "" {
		return 0, apperr.InvalidInput.New("Invalid cursor")
	}
	for i, id := range ids {
		if id == decoded.AfterID {
			return i + 1, nil
		}
	}
	return 0, apperr.InvalidInput.New("Invalid cursor")
}

func encodeAfter(id string) (string, error) {
	next, err := cursor.Encode(playlistTrackCursor{Version: 1, AfterID: id})
	if err != nil {
		return "", fmt.Errorf("encode cursor: %w", err)
	}
	return next, nil
}
