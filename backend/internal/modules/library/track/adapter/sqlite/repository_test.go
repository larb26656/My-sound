package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestGetByID(t *testing.T) {
	t.Run("ReturnsCreatedTrack", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		now := time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC)
		cover := "cover"
		track := domain.NewTrack("original", "artist", &cover, "audio", 42, now)
		require.NoError(t, repo.Create(ctx, track))

		// Act
		got, err := repo.GetByID(ctx, track.ID())

		// Assert
		require.NoError(t, err)
		require.Equal(t, track, got)
	})
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := domain.NewTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID()))

		// Act
		_, err := repo.GetByID(ctx, track.ID())

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestUpdateMetadata(t *testing.T) {
	t.Run("PreservesStateUpdatedSeparately", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		db := testkit.NewDatabase(t)
		repo := NewRepository(db)
		now := time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC)
		cover := "cover"
		track := domain.NewTrack("original", "artist", &cover, "audio", 42, now)
		require.NoError(t, repo.Create(ctx, track))
		_, err := db.ExecContext(ctx, `INSERT INTO files (id, bucket, object_key, original_name, allowed_media_types, byte_limit, created_at, confirmation_deadline) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, "file-1", "track-audio", "one", "one.wav", "[]", 100, 1, 2)
		require.NoError(t, err)
		metadataTrack, err := repo.GetByID(ctx, track.ID())
		require.NoError(t, err)
		stateTrack, err := repo.GetByID(ctx, track.ID())
		require.NoError(t, err)

		// Act
		require.NoError(t, stateTrack.AttachAudio("file-1", 17, now))
		require.NoError(t, repo.UpdateState(ctx, stateTrack))
		metadataTrack.EditMetadata("updated", "new artist", now.Add(time.Hour))
		require.NoError(t, repo.UpdateMetadata(ctx, metadataTrack))
		got, err := repo.GetByID(ctx, track.ID())

		// Assert
		require.NoError(t, err)
		require.Equal(t, domain.Ready, got.State())
		require.Equal(t, "updated", got.Title())
		require.Equal(t, "new artist", got.Artist())
		require.Equal(t, now.Add(time.Hour), got.UpdatedAt())
		require.Equal(t, &cover, got.CoverKey())
		require.Equal(t, "audio", got.AudioKey())
		require.Equal(t, 17, got.DurationSeconds())
	})
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := domain.NewTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID()))

		// Act
		err := repo.UpdateMetadata(ctx, track)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestUpdateState(t *testing.T) {
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := domain.NewTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID()))

		// Act
		err := repo.UpdateState(ctx, track)

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestDelete(t *testing.T) {
	t.Run("ReturnsNotFoundAfterTrackIsDeleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		track := domain.NewTrack("title", "artist", nil, "audio", 10, time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
		require.NoError(t, repo.Create(ctx, track))
		require.NoError(t, repo.Delete(ctx, track.ID()))

		// Act
		err := repo.Delete(ctx, track.ID())

		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestListTracksWithTiedCreationTimes(t *testing.T) {
	// Arrange
	ctx := context.Background()
	repo := NewRepository(testkit.NewDatabase(t))
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"c", "a", "b"} {
		track, err := domain.RestoreTrack(domain.StoredTrack{ID: id, Title: "title", Artist: "artist", AudioKey: "audio", DurationSeconds: 1, State: domain.Draft, CreatedAt: now, UpdatedAt: now})
		require.NoError(t, err)
		require.NoError(t, repo.Create(ctx, track))
	}
	// Act
	first, err := repo.List(ctx, nil, 1)
	require.NoError(t, err)
	second, err := repo.List(ctx, &repository.TrackListCursor{CreatedAt: now.UnixNano(), ID: first[0].ID()}, 2)
	// Assert
	require.NoError(t, err)
	require.Equal(t, "a", first[0].ID())
	require.Equal(t, []string{"b", "c"}, []string{second[0].ID(), second[1].ID()})
}
