package domain

import (
	"time"

	"github.com/google/uuid"
)

type State string

const (
	Draft State = "draft"
	Ready State = "ready"
)

type Track struct {
	ID              string
	Title           string
	Artist          string
	CoverKey        *string
	AudioKey        string
	AudioFileID     *string
	DurationSeconds int
	State           State
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func NewTrack(title, artist string, coverKey *string, audioKey string, durationSeconds int, now time.Time) *Track {
	return &Track{
		ID:              uuid.NewString(),
		Title:           title,
		Artist:          artist,
		CoverKey:        coverKey,
		AudioKey:        audioKey,
		DurationSeconds: durationSeconds,
		CreatedAt:       now.UTC(),
		UpdatedAt:       now.UTC(),
		State:           Draft,
	}
}

func (t *Track) EditMetadata(title, artist string, now time.Time) {
	t.Title = title
	t.Artist = artist
	t.UpdatedAt = now.UTC()
}

// AttachAudio associates a confirmed file with the track.
func (t *Track) AttachAudio(fileID string, now time.Time) {
	t.AudioFileID = &fileID
	t.State = Ready
	t.UpdatedAt = now.UTC()
}
