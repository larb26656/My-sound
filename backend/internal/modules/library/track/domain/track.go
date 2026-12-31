package domain

import "time"

type State string

const (
	Draft State = "draft"
	Ready State = "ready"
)

type Track struct {
	ID, Title, Artist, AudioKey        string
	CoverKey, AudioFileID, CoverFileID *string
	DurationSeconds                    int
	State                              State
	CreatedAt, UpdatedAt               time.Time
}
