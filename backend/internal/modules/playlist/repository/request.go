package repository

import "github.com/google/uuid"

type PlaylistListCursor struct {
	CreatedAt int64  `json:"createdAt"`
	ID        string `json:"id"`
}

func (c PlaylistListCursor) ValidateCursor() error {
	_, err := uuid.Parse(c.ID)
	return err
}
