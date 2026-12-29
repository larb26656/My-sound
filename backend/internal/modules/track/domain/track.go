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
	id              string
	title           string
	artist          string
	coverKey        *string
	coverFileID     *string
	audioKey        string
	audioFileID     *string
	durationSeconds int
	state           State
	createdAt       time.Time
	updatedAt       time.Time
}

func NewTrack(title, artist string, coverKey *string, audioKey string, durationSeconds int, now time.Time) *Track {
	return &Track{
		id:              uuid.NewString(),
		title:           title,
		artist:          artist,
		coverKey:        cloneString(coverKey),
		audioKey:        audioKey,
		durationSeconds: durationSeconds,
		createdAt:       now.UTC(),
		updatedAt:       now.UTC(),
		state:           Draft,
	}
}

func (t *Track) EditMetadata(title, artist string, now time.Time) {
	t.title = title
	t.artist = artist
	t.updatedAt = now.UTC()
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

func (t *Track) CoverFileID() *string { return cloneString(t.coverFileID) }

func (t *Track) SetCover(fileID *string, now time.Time) {
	t.coverFileID = cloneString(fileID)
	t.coverKey = nil
	t.updatedAt = now.UTC()
}

// AttachAudio associates a confirmed audio file and its measured duration.
func (t *Track) AttachAudio(fileID string, duration int, now time.Time) error {
	if strings.TrimSpace(fileID) == "" || duration < 0 {
		return fmt.Errorf("invalid audio details")
	}
	t.audioFileID = &fileID
	t.durationSeconds = duration
	t.state = Ready
	t.updatedAt = now.UTC()
	return nil
}

// restoreTrackAudio reconstructs persisted audio state without changing timestamps.
func restoreTrackAudio(t *Track, state State, fileID *string, duration int) error {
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

func cloneString(value *string) *string {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

type StoredTrack struct {
	ID, Title, Artist, AudioKey        string
	CoverKey, AudioFileID, CoverFileID *string
	DurationSeconds                    int
	State                              State
	CreatedAt, UpdatedAt               time.Time
}

func RestoreTrack(stored StoredTrack) (*Track, error) {
	if strings.TrimSpace(stored.ID) == "" {
		return nil, fmt.Errorf("invalid track ID")
	}
	t := &Track{id: stored.ID, title: stored.Title, artist: stored.Artist, coverKey: cloneString(stored.CoverKey), coverFileID: cloneString(stored.CoverFileID), audioKey: stored.AudioKey, createdAt: stored.CreatedAt, updatedAt: stored.UpdatedAt}
	if err := restoreTrackAudio(t, stored.State, stored.AudioFileID, stored.DurationSeconds); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Track) ID() string           { return t.id }
func (t *Track) Title() string        { return t.title }
func (t *Track) Artist() string       { return t.artist }
func (t *Track) CoverKey() *string    { return cloneString(t.coverKey) }
func (t *Track) AudioKey() string     { return t.audioKey }
func (t *Track) CreatedAt() time.Time { return t.createdAt }
func (t *Track) UpdatedAt() time.Time { return t.updatedAt }
