package domain_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/plot/backend/internal/modules/track/domain"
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
		id, err := uuid.Parse(track.ID)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, id)
		require.Equal(t, "Title", track.Title)
		require.Equal(t, "Artist", track.Artist)
		require.Equal(t, &cover, track.CoverKey)
		require.Equal(t, "audio/one.mp3", track.AudioKey)
		require.Equal(t, 180, track.DurationSeconds)
		require.Equal(t, domain.Draft, track.State)
		require.Equal(t, now.UTC(), track.CreatedAt)
		require.Equal(t, now.UTC(), track.UpdatedAt)
	})
}

func TestEditMetadata(t *testing.T) {
	t.Run("UpdatesFieldsAndTimestamp", func(t *testing.T) {
		// Arrange
		created := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
		updated := created.Add(time.Hour).In(time.FixedZone("ICT", 7*60*60))
		track := domain.NewTrack("Old title", "Old artist", nil, "audio/one.mp3", 180, created)
		id := track.ID

		// Act
		track.EditMetadata("New title", "New artist", updated)

		// Assert
		require.Equal(t, "New title", track.Title)
		require.Equal(t, "New artist", track.Artist)
		require.Equal(t, updated.UTC(), track.UpdatedAt)
		require.Equal(t, created, track.CreatedAt)
		require.Equal(t, id, track.ID)
		require.Nil(t, track.CoverKey)
		require.Equal(t, "audio/one.mp3", track.AudioKey)
		require.Equal(t, 180, track.DurationSeconds)
		require.Equal(t, domain.Draft, track.State)
	})
}

func TestUpdateToReady(t *testing.T) {
	t.Run("ChangesState", func(t *testing.T) {
		// Arrange
		track := domain.NewTrack("Title", "Artist", nil, "audio/one.mp3", 180, time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC))

		// Act
		track.UpdateToReady()

		// Assert
		require.Equal(t, domain.Ready, track.State)
	})
}
