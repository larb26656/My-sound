package repository

import "github.com/google/uuid"

// TrackViewListCursor is the decoded position in the Track view list.
type TrackViewListCursor struct {
	CreatedAt int64  `json:"createdAt"`
	ID        string `json:"id"`
}

func (c TrackViewListCursor) ValidateCursor() error {
	_, err := uuid.Parse(c.ID)
	return err
}
