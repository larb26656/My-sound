package repository

import "github.com/google/uuid"

type RadioStationListCursor struct {
	CreatedAt int64  `json:"createdAt"`
	ID        string `json:"id"`
}

func (c RadioStationListCursor) ValidateCursor() error {
	_, err := uuid.Parse(c.ID)
	return err
}
