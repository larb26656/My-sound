package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playback/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

var updatedAt = time.Date(2026, 1, 1, 0, 0, 0, 123, time.UTC)

func requireCode(t *testing.T, err error, want apperr.Definition) {
	t.Helper()
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, want.Code, failure.Code)
}

func insertTrack(t *testing.T, pool *database.Pool, id string) {
	t.Helper()
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,180,'draft',1,1)`, id, id, id)
	require.NoError(t, err)
}

func TestGet(t *testing.T) {
	t.Run("should return stored playback progress", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "track")
		progress := &model.Progress{TrackID: "track", PositionSeconds: 42, UpdatedAt: updatedAt}
		require.NoError(t, repo.Upsert(ctx, progress))

		// Act
		got, err := repo.Get(ctx, "track")

		// Assert
		require.NoError(t, err)
		require.Equal(t, progress.TrackID, got.TrackID)
		require.Equal(t, progress.PositionSeconds, got.PositionSeconds)
		require.Equal(t, progress.UpdatedAt.UnixNano(), got.UpdatedAt.UnixNano())
	})

	t.Run("should return not found when progress does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		_, err := repo.Get(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestLatest(t *testing.T) {
	t.Run("should return the most recently updated progress", func(t *testing.T) {
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "older")
		insertTrack(t, pool, "newer")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "older", PositionSeconds: 12, UpdatedAt: updatedAt}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "newer", PositionSeconds: 42, UpdatedAt: updatedAt.Add(time.Hour)}))

		got, err := repo.Latest(ctx)

		require.NoError(t, err)
		require.Equal(t, "newer", got.TrackID)
		require.Equal(t, 42, got.PositionSeconds)
	})

	t.Run("should skip progress at the start of a track", func(t *testing.T) {
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "started")
		insertTrack(t, pool, "unstarted")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "started", PositionSeconds: 8, UpdatedAt: updatedAt}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "unstarted", PositionSeconds: 0, UpdatedAt: updatedAt.Add(time.Hour)}))

		got, err := repo.Latest(ctx)

		require.NoError(t, err)
		require.Equal(t, "started", got.TrackID)
	})

	t.Run("should return not found when no resumable progress exists", func(t *testing.T) {
		repo := NewRepository(testkit.NewDatabase(t))

		_, err := repo.Latest(context.Background())

		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestKeepLatest(t *testing.T) {
	t.Run("should keep only the most recently updated progress", func(t *testing.T) {
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "oldest")
		insertTrack(t, pool, "older")
		insertTrack(t, pool, "newer")
		insertTrack(t, pool, "newest")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "oldest", PositionSeconds: 10, UpdatedAt: updatedAt}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "older", PositionSeconds: 20, UpdatedAt: updatedAt.Add(time.Hour)}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "newer", PositionSeconds: 30, UpdatedAt: updatedAt.Add(2 * time.Hour)}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "newest", PositionSeconds: 40, UpdatedAt: updatedAt.Add(3 * time.Hour)}))

		err := repo.KeepLatest(ctx, 3)

		require.NoError(t, err)
		_, err = repo.Get(ctx, "oldest")
		requireCode(t, err, apperr.ResourceNotFound)
		for _, trackID := range []string{"older", "newer", "newest"} {
			got, err := repo.Get(ctx, trackID)
			require.NoError(t, err)
			require.Equal(t, trackID, got.TrackID)
		}
	})

	t.Run("should keep every row when fewer than the limit exist", func(t *testing.T) {
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "first")
		insertTrack(t, pool, "second")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "first", PositionSeconds: 10, UpdatedAt: updatedAt}))
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "second", PositionSeconds: 20, UpdatedAt: updatedAt.Add(time.Hour)}))

		err := repo.KeepLatest(ctx, 3)

		require.NoError(t, err)
		for _, trackID := range []string{"first", "second"} {
			got, err := repo.Get(ctx, trackID)
			require.NoError(t, err)
			require.Equal(t, trackID, got.TrackID)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("should remove stored playback progress", func(t *testing.T) {
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "track")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "track", PositionSeconds: 42, UpdatedAt: updatedAt}))

		err := repo.Delete(ctx, "track")

		require.NoError(t, err)
		_, err = repo.Get(ctx, "track")
		requireCode(t, err, apperr.ResourceNotFound)
	})

	t.Run("should succeed when progress is already missing", func(t *testing.T) {
		err := NewRepository(testkit.NewDatabase(t)).Delete(context.Background(), "missing")
		require.NoError(t, err)
	})
}

func TestUpsert(t *testing.T) {
	t.Run("should insert playback progress", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "track")
		progress := &model.Progress{TrackID: "track", PositionSeconds: 12, UpdatedAt: updatedAt}

		// Act
		err := repo.Upsert(ctx, progress)

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, "track")
		require.NoError(t, err)
		require.Equal(t, 12, got.PositionSeconds)
	})

	t.Run("should replace existing playback progress", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "track")
		require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "track", PositionSeconds: 12, UpdatedAt: updatedAt}))
		replaced := &model.Progress{TrackID: "track", PositionSeconds: 42, UpdatedAt: updatedAt.Add(time.Hour)}

		// Act
		err := repo.Upsert(ctx, replaced)

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, "track")
		require.NoError(t, err)
		require.Equal(t, 42, got.PositionSeconds)
		require.Equal(t, replaced.UpdatedAt.UnixNano(), got.UpdatedAt.UnixNano())
	})

	t.Run("should reject progress without a track", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		err := repo.Upsert(context.Background(), &model.Progress{TrackID: "missing", PositionSeconds: 1, UpdatedAt: updatedAt})

		// Assert
		require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
	})

	t.Run("should reject a negative position", func(t *testing.T) {
		// Arrange
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "track")

		// Act
		err := repo.Upsert(context.Background(), &model.Progress{TrackID: "track", PositionSeconds: -1, UpdatedAt: updatedAt})

		// Assert
		require.ErrorContains(t, err, "CHECK constraint failed")
	})
}

func TestPlaybackProgressCascadesWhenTrackIsDeleted(t *testing.T) {
	// Arrange
	ctx := context.Background()
	pool := testkit.NewDatabase(t)
	repo := NewRepository(pool)
	insertTrack(t, pool, "track")
	require.NoError(t, repo.Upsert(ctx, &model.Progress{TrackID: "track", PositionSeconds: 42, UpdatedAt: updatedAt}))

	// Act
	_, err := pool.Exec(`DELETE FROM tracks WHERE id = ?`, "track")

	// Assert
	require.NoError(t, err)
	_, err = repo.Get(ctx, "track")
	requireCode(t, err, apperr.ResourceNotFound)
}

func TestPlaybackProgressPersistsAfterReopeningTheDatabase(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "playback.db")
	pool, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	testkit.Migrate(t, pool.DB)
	insertTrack(t, pool, "track")
	progress := &model.Progress{TrackID: "track", PositionSeconds: 42, UpdatedAt: updatedAt}
	require.NoError(t, NewRepository(pool).Upsert(ctx, progress))
	require.NoError(t, pool.Close())

	// Act
	pool, err = database.NewPool(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	got, err := NewRepository(pool).Get(ctx, "track")

	// Assert
	require.NoError(t, err)
	require.Equal(t, progress.TrackID, got.TrackID)
	require.Equal(t, progress.PositionSeconds, got.PositionSeconds)
	require.Equal(t, progress.UpdatedAt.UnixNano(), got.UpdatedAt.UnixNano())
}
