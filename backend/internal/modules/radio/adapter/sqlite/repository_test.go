package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/radio/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/radio/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

var createdAt = time.Date(2026, 1, 1, 0, 0, 0, 123, time.UTC)

func requireCode(t *testing.T, err error, want apperr.Definition) {
	t.Helper()
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, want.Code, failure.Code)
}

func restoreStation(t *testing.T, id, name, streamURL string, at time.Time, cover *string) *domain.RadioStation {
	t.Helper()
	return domain.RestoreRadioStation(domain.StoredRadioStation{
		ID: id, Name: name, StreamURL: streamURL, CreatedAt: at, CoverFileID: cover,
	})
}

func persistStation(t *testing.T, repo *Repository, station *domain.RadioStation) {
	t.Helper()
	require.NoError(t, repo.Create(context.Background(), station))
}

func insertFile(t *testing.T, pool *database.Pool, id string) *string {
	t.Helper()
	_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'public',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(t, err)
	return &id
}

func stationIDs(stations []*domain.RadioStation) []string {
	ids := make([]string, 0, len(stations))
	for _, station := range stations {
		ids = append(ids, station.ID())
	}
	return ids
}

func TestCreate(t *testing.T) {
	t.Run("should persist a radio station", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		station, err := domain.NewRadioStation("Jazz FM", "https://radio.example.com/live", createdAt)
		require.NoError(t, err)

		// Act
		err = repo.Create(ctx, station)

		// Assert
		require.NoError(t, err)
		got, err := repo.GetByID(ctx, station.ID())
		require.NoError(t, err)
		require.Equal(t, station, got)
	})

	t.Run("should allow duplicate names and stream URLs", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		first := restoreStation(t, "first", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
		second := restoreStation(t, "second", "Jazz FM", "https://radio.example.com/live", createdAt.Add(time.Hour), nil)

		// Act
		require.NoError(t, repo.Create(ctx, first))
		err := repo.Create(ctx, second)

		// Assert
		require.NoError(t, err)
		gotFirst, err := repo.GetByID(ctx, first.ID())
		require.NoError(t, err)
		gotSecond, err := repo.GetByID(ctx, second.ID())
		require.NoError(t, err)
		require.Equal(t, first, gotFirst)
		require.Equal(t, second, gotSecond)
	})
}

func TestGetByID(t *testing.T) {
	t.Run("should return a stored radio station including its cover", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		station := restoreStation(t, "station", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
		persistStation(t, repo, station)
		cover := insertFile(t, pool, "cover-file")
		station.SetCoverFileID(cover)
		require.NoError(t, repo.Update(ctx, station))

		// Act
		got, err := repo.GetByID(ctx, station.ID())

		// Assert
		require.NoError(t, err)
		require.Equal(t, station, got)
		require.Equal(t, cover, got.CoverFileID())
	})

	t.Run("should return not found when the station does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		_, err := repo.GetByID(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestList(t *testing.T) {
	t.Run("should return an empty list when no stations exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		got, err := repo.List(context.Background(), nil, 10)

		// Assert
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("should return the newest stations first", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		persistStation(t, repo, restoreStation(t, "a", "A", "https://radio.example.com/a", createdAt, nil))
		persistStation(t, repo, restoreStation(t, "b", "B", "https://radio.example.com/b", createdAt.Add(2*time.Hour), nil))
		persistStation(t, repo, restoreStation(t, "c", "C", "https://radio.example.com/c", createdAt.Add(time.Hour), nil))

		// Act
		got, err := repo.List(ctx, nil, 10)

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"b", "c", "a"}, stationIDs(got))
	})

	t.Run("should order by ID when creation times are equal", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		for _, id := range []string{"c", "a", "b"} {
			persistStation(t, repo, restoreStation(t, id, id, "https://radio.example.com/"+id, createdAt, nil))
		}

		// Act
		got, err := repo.List(ctx, nil, 10)

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"a", "b", "c"}, stationIDs(got))
	})

	t.Run("should continue after the cursor position", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		for _, id := range []string{
			"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb",
			"cccccccc-cccc-cccc-cccc-cccccccccccc",
		} {
			persistStation(t, repo, restoreStation(t, id, id, "https://radio.example.com/"+id, createdAt, nil))
		}

		// Act
		first, err := repo.List(ctx, nil, 1)
		require.NoError(t, err)
		rest, err := repo.List(ctx, &repository.RadioStationListCursor{CreatedAt: createdAt.UnixNano(), ID: first[0].ID()}, 2)

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"}, stationIDs(first))
		require.Equal(t, []string{"bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", "cccccccc-cccc-cccc-cccc-cccccccccccc"}, stationIDs(rest))
	})
}

func TestUpdate(t *testing.T) {
	t.Run("should persist the new details and cover", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		station := restoreStation(t, "station", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
		persistStation(t, repo, station)
		cover := insertFile(t, pool, "cover-file")
		require.NoError(t, station.Edit("Late Jazz", "http://radio.example.com:8000/new"))
		station.SetCoverFileID(cover)

		// Act
		err := repo.Update(ctx, station)

		// Assert
		require.NoError(t, err)
		got, err := repo.GetByID(ctx, station.ID())
		require.NoError(t, err)
		require.Equal(t, "Late Jazz", got.Name())
		require.Equal(t, "http://radio.example.com:8000/new", got.StreamURL())
		require.Equal(t, createdAt, got.CreatedAt())
		require.Equal(t, cover, got.CoverFileID())
	})

	t.Run("should return not found when the station does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))
		station := restoreStation(t, "missing", "Jazz FM", "https://radio.example.com/live", createdAt, nil)

		// Act
		err := repo.Update(context.Background(), station)

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})

	t.Run("should reject an unknown cover file", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		station := restoreStation(t, "station", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
		persistStation(t, repo, station)
		missing := "missing-file"
		station.SetCoverFileID(&missing)

		// Act
		err := repo.Update(ctx, station)

		// Assert
		require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
	})
}

func TestDelete(t *testing.T) {
	t.Run("should remove only the given station", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		removed := restoreStation(t, "removed", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
		kept := restoreStation(t, "kept", "Jazz FM", "https://radio.example.com/live", createdAt.Add(time.Hour), nil)
		persistStation(t, repo, removed)
		persistStation(t, repo, kept)

		// Act
		err := repo.Delete(ctx, removed.ID())

		// Assert
		require.NoError(t, err)
		_, err = repo.GetByID(ctx, removed.ID())
		requireCode(t, err, apperr.ResourceNotFound)
		got, err := repo.GetByID(ctx, kept.ID())
		require.NoError(t, err)
		require.Equal(t, kept, got)
	})

	t.Run("should return not found when the station does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		err := repo.Delete(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestRadioStationPersistsAfterReopeningTheDatabase(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "radio.db")
	pool, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	testkit.Migrate(t, pool.DB)
	repo := NewRepository(pool)
	station := restoreStation(t, "station", "Jazz FM", "https://radio.example.com/live", createdAt, nil)
	persistStation(t, repo, station)
	cover := insertFile(t, pool, "cover-file")
	station.SetCoverFileID(cover)
	require.NoError(t, repo.Update(ctx, station))
	require.NoError(t, pool.Close())

	// Act
	pool, err = database.NewPool(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	got, err := NewRepository(pool).GetByID(ctx, station.ID())

	// Assert
	require.NoError(t, err)
	require.Equal(t, station.ID(), got.ID())
	require.Equal(t, station.Name(), got.Name())
	require.Equal(t, station.StreamURL(), got.StreamURL())
	require.Equal(t, station.CreatedAt().UnixNano(), got.CreatedAt().UnixNano())
	require.Equal(t, cover, got.CoverFileID())
}
