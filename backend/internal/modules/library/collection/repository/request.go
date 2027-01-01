package repository

import "github.com/google/uuid"

type CollectionListCursor struct {
	CreatedAt int64  `json:"createdAt"`
	ID        string `json:"id"`
}

func (c CollectionListCursor) ValidateCursor() error {
	_, err := uuid.Parse(c.ID)
	return err
}
