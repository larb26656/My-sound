package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func newFile(t *testing.T, key string, now time.Time) *domain.File {
	t.Helper()
	file, err := domain.NewFile(domain.NewFileInput{Bucket: "music", ObjectKey: key, OriginalName: "เพลง.mp3", AllowedMediaTypes: []string{"audio/mpeg", "audio/wav"}, ValidatorID: "audio", ByteLimit: 100, CreatedAt: now, ConfirmationDeadline: now.Add(24 * time.Hour)})
	require.NoError(t, err)
	return file
}

func requireCode(t *testing.T, err error, code string) {
	t.Helper()
	var appErr *apperr.AppError
	require.ErrorAs(t, err, &appErr)
	require.Equal(t, code, appErr.Code)
}

func TestCreate(t *testing.T) {
	t.Run("should persist a pending file", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "เพลง/example.mp3", time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC))

		// Act
		err := repo.Create(ctx, file)

		// Assert
		require.NoError(t, err)
		got, err := repo.GetByID(ctx, file.ID())
		require.NoError(t, err)
		require.Equal(t, file, got)
	})
	t.Run("should reject a duplicate location", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		now := time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC)
		require.NoError(t, repo.Create(ctx, newFile(t, "เพลง/example.mp3", now)))

		// Act
		err := repo.Create(ctx, newFile(t, "เพลง/example.mp3", now))

		// Assert
		requireCode(t, err, apperr.ResourceConflict.Code)
	})
}

func TestGetByID(t *testing.T) {
	t.Run("should return a stored file", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "เพลง/example.mp3", time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC))
		require.NoError(t, repo.Create(ctx, file))

		// Act
		got, err := repo.GetByID(ctx, file.ID())

		// Assert
		require.NoError(t, err)
		require.Equal(t, file, got)
	})
	t.Run("should reject a missing file", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		_, err := repo.GetByID(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound.Code)
	})
}

func TestGetByLocation(t *testing.T) {
	t.Run("should return a stored file", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "เพลง/example.mp3", time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC))
		require.NoError(t, repo.Create(ctx, file))

		// Act
		got, err := repo.GetByLocation(ctx, file.Bucket(), file.ObjectKey())

		// Assert
		require.NoError(t, err)
		require.Equal(t, file, got)
	})
	t.Run("should reject a missing location", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "เพลง/example.mp3", time.Date(2025, 1, 1, 0, 0, 0, 123, time.UTC))
		require.NoError(t, repo.Create(ctx, file))

		// Act
		_, err := repo.GetByLocation(ctx, file.Bucket(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound.Code)
	})
}

func TestUpdateState(t *testing.T) {
	t.Run("persists ready and rejects a stale transition", func(t *testing.T) {
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "audio", time.Now().UTC())
		require.NoError(t, repo.Create(ctx, file))
		stale, err := repo.GetByID(ctx, file.ID())
		require.NoError(t, err)
		require.NoError(t, file.MarkReady("audio/mpeg", 42))
		require.NoError(t, repo.UpdateState(ctx, file))
		require.NoError(t, stale.Reject("invalid content"))
		requireCode(t, repo.UpdateState(ctx, stale), domain.ErrFileNotPending.Code)
		got, err := repo.GetByID(ctx, file.ID())
		require.NoError(t, err)
		require.Equal(t, file, got)
	})
	t.Run("persists a rejected file", func(t *testing.T) {
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "audio", time.Now().UTC())
		require.NoError(t, repo.Create(ctx, file))
		require.NoError(t, file.Reject("invalid content"))
		require.NoError(t, repo.UpdateState(ctx, file))
		got, err := repo.GetByID(ctx, file.ID())
		require.NoError(t, err)
		require.Equal(t, file, got)
	})
}

func TestCleanup(t *testing.T) {
	ctx := context.Background()
	repo := NewRepository(testkit.NewDatabase(t))
	now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	pending := newFile(t, "pending", now)
	rejected := newFile(t, "rejected", now)
	ready := newFile(t, "ready", now)
	recent := newFile(t, "recent", now.Add(48*time.Hour))
	for _, file := range []*domain.File{pending, rejected, ready, recent} {
		require.NoError(t, repo.Create(ctx, file))
	}
	require.NoError(t, rejected.Reject("invalid"))
	require.NoError(t, repo.UpdateState(ctx, rejected))
	require.NoError(t, ready.MarkReady("audio/mpeg", 4))
	require.NoError(t, repo.UpdateState(ctx, ready))
	cutoff := now.Add(24 * time.Hour)
	first, err := repo.ListCleanupCandidates(ctx, cutoff, "", 1)
	require.NoError(t, err)
	require.Len(t, first, 1)
	second, err := repo.ListCleanupCandidates(ctx, cutoff, first[0].ID(), 1)
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.ElementsMatch(t, []string{pending.ID(), rejected.ID()}, []string{first[0].ID(), second[0].ID()})
	third, err := repo.ListCleanupCandidates(ctx, cutoff, second[0].ID(), 1)
	require.NoError(t, err)
	require.Empty(t, third)
	requireCode(t, repo.DeleteExpired(ctx, ready.ID(), cutoff, cutoff), apperr.ResourceConflict.Code)
	requireCode(t, repo.DeleteExpired(ctx, recent.ID(), cutoff, cutoff), apperr.ResourceConflict.Code)
	requireCode(t, repo.DeleteExpired(ctx, rejected.ID(), cutoff, cutoff.Add(-time.Nanosecond)), apperr.ResourceConflict.Code)
	require.NoError(t, repo.DeleteExpired(ctx, pending.ID(), cutoff, cutoff))
	require.NoError(t, repo.DeleteExpired(ctx, rejected.ID(), cutoff, cutoff))
	_, err = repo.GetByID(ctx, pending.ID())
	requireCode(t, err, apperr.ResourceNotFound.Code)
}

func TestListByBuckets(t *testing.T) {
	t.Run("should return files in the requested buckets ordered by ID", func(t *testing.T) {
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		legacy, err := domain.RestoreFile(domain.StoredFile{ID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", NewFileInput: domain.NewFileInput{Bucket: "covers", ObjectKey: "legacy", OriginalName: "cover.webp", AllowedMediaTypes: []string{"image/webp"}, ByteLimit: 100, CreatedAt: now, ConfirmationDeadline: now.Add(time.Hour)}, State: domain.Pending})
		require.NoError(t, err)
		current := newFile(t, "current", now)
		require.NoError(t, repo.Create(ctx, current))
		require.NoError(t, repo.Create(ctx, legacy))

		got, err := repo.ListByBuckets(ctx, []string{"covers"})
		require.NoError(t, err)
		require.Len(t, got, 1)
		require.Equal(t, legacy.ID(), got[0].ID())
	})
}

func TestUpdateLocation(t *testing.T) {
	t.Run("should persist a migrated bucket and object key", func(t *testing.T) {
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		file := newFile(t, "audio", time.Now().UTC())
		require.NoError(t, repo.Create(ctx, file))
		require.NoError(t, file.Relocate("private", "tracks/song.mp3"))
		require.NoError(t, repo.UpdateLocation(ctx, file))
		got, err := repo.GetByID(ctx, file.ID())
		require.NoError(t, err)
		require.Equal(t, "private", got.Bucket())
		require.Equal(t, "tracks/song.mp3", got.ObjectKey())
	})
}

func TestRepositoryTransaction(t *testing.T) {
	ctx := context.Background()
	db := testkit.NewDatabase(t)
	repo := NewRepository(db)
	file := newFile(t, "audio", time.Now().UTC())
	rollback := errors.New("rollback")
	err := db.WithinTransaction(ctx, func(txctx context.Context) error { require.NoError(t, repo.Create(txctx, file)); return rollback })
	require.ErrorIs(t, err, rollback)
	_, err = repo.GetByID(ctx, file.ID())
	requireCode(t, err, apperr.ResourceNotFound.Code)
}
