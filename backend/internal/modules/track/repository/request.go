package repository

import "github.com/google/uuid"

type TrackListCursor struct {
	CreatedAt int64  `json:"createdAt"`
	ID        string `json:"id"`
}

func (c TrackListCursor) ValidateCursor() error {
	_, err := uuid.Parse(c.ID)
	return err
}
