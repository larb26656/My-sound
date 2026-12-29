package domain

import (
	"fmt"
	"strings"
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
	audioFileID     *string
	durationSeconds int
	state           State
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
		durationSeconds: durationSeconds,
		CreatedAt:       now.UTC(),
		UpdatedAt:       now.UTC(),
		state:           Draft,
	}
}

func (t *Track) EditMetadata(title, artist string, now time.Time) {
	t.Title = title
	t.Artist = artist
	t.UpdatedAt = now.UTC()
}

// State returns the track state.
func (t *Track) State() State { return t.state }

// AudioFileID returns a copy of the attached file ID.
func (t *Track) AudioFileID() *string {
	if t.audioFileID == nil {
		return nil
	}
	id := *t.audioFileID
	return &id
}

func (t *Track) DurationSeconds() int { return t.durationSeconds }

// AttachAudio associates a confirmed audio file and its measured duration.
func (t *Track) AttachAudio(fileID string, duration int, now time.Time) error {
	if strings.TrimSpace(fileID) == "" || duration < 0 {
		return fmt.Errorf("invalid audio details")
	}
	t.audioFileID = &fileID
	t.durationSeconds = duration
	t.state = Ready
	t.UpdatedAt = now.UTC()
	return nil
}

// RestoreTrackAudio reconstructs persisted audio state without changing timestamps.
func RestoreTrackAudio(t *Track, state State, fileID *string, duration int) error {
	if duration < 0 {
		return fmt.Errorf("invalid track duration")
	}
	switch state {
	case Draft:
		if fileID != nil {
			return fmt.Errorf("draft track has an audio file")
		}
		t.state, t.audioFileID, t.durationSeconds = state, nil, duration
	case Ready:
		if fileID == nil || strings.TrimSpace(*fileID) == "" {
			return fmt.Errorf("ready track has no audio file")
		}
		id := *fileID
		t.state, t.audioFileID, t.durationSeconds = state, &id, duration
	default:
		return fmt.Errorf("invalid track state %q", state)
	}
	return nil
}
