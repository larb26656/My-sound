package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/stretchr/testify/require"
)

func TestNewTrack(t *testing.T) {
	t.Run("InitializesDraft", func(t *testing.T) {
		// Arrange
		now := time.Date(2026, 12, 29, 12, 0, 0, 0, time.FixedZone("ICT", 7*60*60))
		cover := "covers/one.jpg"

		// Act
		track := domain.NewTrack("Title", "Artist", &cover, "audio/one.mp3", 180, now)

		// Assert
		id, err := uuid.Parse(track.ID())
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, id)
		require.Equal(t, "Title", track.Title())
		require.Equal(t, "Artist", track.Artist())
		require.Equal(t, &cover, track.CoverKey())
		require.Equal(t, "audio/one.mp3", track.AudioKey())
		require.Equal(t, 180, track.DurationSeconds())
		require.Equal(t, domain.Draft, track.State())
		require.Equal(t, now.UTC(), track.CreatedAt())
		require.Equal(t, now.UTC(), track.UpdatedAt())
	})
}

func TestEditMetadata(t *testing.T) {
	t.Run("UpdatesFieldsAndTimestamp", func(t *testing.T) {
		// Arrange
		created := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
		updated := created.Add(time.Hour).In(time.FixedZone("ICT", 7*60*60))
		track := domain.NewTrack("Old title", "Old artist", nil, "audio/one.mp3", 180, created)
		id := track.ID()

		// Act
		track.EditMetadata("New title", "New artist", updated)

		// Assert
		require.Equal(t, "New title", track.Title())
		require.Equal(t, "New artist", track.Artist())
		require.Equal(t, updated.UTC(), track.UpdatedAt())
		require.Equal(t, created, track.CreatedAt())
		require.Equal(t, id, track.ID())
		require.Nil(t, track.CoverKey())
		require.Equal(t, "audio/one.mp3", track.AudioKey())
		require.Equal(t, 180, track.DurationSeconds())
		require.Equal(t, domain.Draft, track.State())
	})
}

func TestAttachAudio(t *testing.T) {
	t.Run("updates audio and protects file ID from mutation", func(t *testing.T) {
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		track := domain.NewTrack("Title", "Artist", nil, "", 42, now)
		require.NoError(t, track.AttachAudio("file-id", 17, now.Add(time.Hour)))
		require.Equal(t, domain.Ready, track.State())
		require.Equal(t, 17, track.DurationSeconds())
		require.Equal(t, now.Add(time.Hour), track.UpdatedAt())
		id := track.AudioFileID()
		*id = "changed"
		require.Equal(t, "file-id", *track.AudioFileID())
	})
	t.Run("rejects invalid audio without changing the track", func(t *testing.T) {
		track := domain.NewTrack("Title", "Artist", nil, "", 42, time.Now())
		require.Error(t, track.AttachAudio("", 5, time.Now()))
		require.Error(t, track.AttachAudio("file-id", -1, time.Now()))
		require.Equal(t, domain.Draft, track.State())
		require.Nil(t, track.AudioFileID())
		require.Equal(t, 42, track.DurationSeconds())
	})
}

func TestRestoreTrackAudio(t *testing.T) {
	t.Run("rejects inconsistent persisted state", func(t *testing.T) {
		fileID := "file-id"
		_, err := domain.RestoreTrack(domain.StoredTrack{ID: "id", State: domain.Ready, DurationSeconds: 10})
		require.Error(t, err)
		_, err = domain.RestoreTrack(domain.StoredTrack{ID: "id", State: domain.Draft, AudioFileID: &fileID, DurationSeconds: 10})
		require.Error(t, err)
		_, err = domain.RestoreTrack(domain.StoredTrack{ID: "id", State: domain.Ready, AudioFileID: &fileID, DurationSeconds: -1})
		require.Error(t, err)
	})
}

func TestTrackCoverKeyIsCopied(t *testing.T) {
	cover := "original"
	track := domain.NewTrack("title", "artist", &cover, "audio", 1, time.Now())
	cover = "changed"
	require.Equal(t, "original", *track.CoverKey())
	exposed := track.CoverKey()
	*exposed = "changed again"
	require.Equal(t, "original", *track.CoverKey())
}
