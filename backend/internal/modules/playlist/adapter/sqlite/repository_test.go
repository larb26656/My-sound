package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/repository"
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

func playlist(id, name string, at time.Time, trackIDs ...string) *model.Playlist {
	ids := append([]string{}, trackIDs...)
	return &model.Playlist{ID: id, Name: name, CreatedAt: at, UpdatedAt: at, TrackIDs: ids}
}

func persistPlaylist(t *testing.T, repo *Repository, p *model.Playlist) {
	t.Helper()
	require.NoError(t, repo.Create(context.Background(), p))
	if len(p.TrackIDs) > 0 || p.CoverFileID != nil || p.Description != nil {
		require.NoError(t, repo.Save(context.Background(), p))
	}
}

func insertTrack(t *testing.T, pool *database.Pool, id string) {
	t.Helper()
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,120,'ready',1,1)`, id, id, id)
	require.NoError(t, err)
}

func insertFile(t *testing.T, pool *database.Pool, id string) *string {
	t.Helper()
	_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'public',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(t, err)
	return &id
}

func playlistIDs(playlists []*model.Playlist) []string {
	ids := make([]string, 0, len(playlists))
	for _, p := range playlists {
		ids = append(ids, p.ID)
	}
	return ids
}

func TestCreate(t *testing.T) {
	t.Run("should persist a playlist", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		created := &model.Playlist{ID: "mix", Name: "Mix", CreatedAt: createdAt, UpdatedAt: createdAt}

		// Act
		err := repo.Create(ctx, created)

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, created.ID)
		require.NoError(t, err)
		require.Equal(t, created.ID, got.ID)
		require.Equal(t, created.Name, got.Name)
		require.Nil(t, got.Description)
		require.Empty(t, got.TrackIDs)
		require.Equal(t, created.CreatedAt.UnixNano(), got.CreatedAt.UnixNano())
		require.Equal(t, created.UpdatedAt.UnixNano(), got.UpdatedAt.UnixNano())
	})
}

func TestGet(t *testing.T) {
	t.Run("should return a stored playlist including cover and track order", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "b")
		insertTrack(t, pool, "a")
		cover := insertFile(t, pool, "cover-file")
		description := "Late night"
		stored := playlist("mix", "Mix", createdAt, "b", "a")
		stored.Description = &description
		stored.CoverFileID = cover
		persistPlaylist(t, repo, stored)

		// Act
		got, err := repo.Get(ctx, stored.ID)

		// Assert
		require.NoError(t, err)
		require.Equal(t, stored.ID, got.ID)
		require.Equal(t, stored.Name, got.Name)
		require.Equal(t, stored.Description, got.Description)
		require.Equal(t, cover, got.CoverFileID)
		require.Equal(t, []string{"b", "a"}, got.TrackIDs)
	})

	t.Run("should return not found when the playlist does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		_, err := repo.Get(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})

	t.Run("should order tracks by position then track ID", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "c")
		insertTrack(t, pool, "a")
		insertTrack(t, pool, "b")
		stored := playlist("mix", "Mix", createdAt)
		persistPlaylist(t, repo, stored)
		_, err := pool.Exec(`INSERT INTO playlist_tracks(playlist_id,track_id,position,added_at) VALUES(?,?,?,?), (?,?,?,?), (?,?,?,?)`,
			"mix", "c", 1, 1, "mix", "b", 0, 1, "mix", "a", 0, 1)
		require.NoError(t, err)

		// Act
		got, err := repo.Get(ctx, stored.ID)

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"a", "b", "c"}, got.TrackIDs)
	})
}

func TestList(t *testing.T) {
	t.Run("should return an empty list when no playlists exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		got, err := repo.ListAll(context.Background())

		// Assert
		require.NoError(t, err)
		require.Empty(t, got)
	})

	t.Run("should return the newest playlists first", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))
		persistPlaylist(t, repo, playlist("a", "A", createdAt))
		persistPlaylist(t, repo, playlist("b", "B", createdAt.Add(2*time.Hour)))
		persistPlaylist(t, repo, playlist("c", "C", createdAt.Add(time.Hour)))

		// Act
		got, err := repo.ListAll(context.Background())

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"b", "c", "a"}, playlistIDs(got))
	})

	t.Run("should order by ID when creation times are equal", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))
		for _, id := range []string{"c", "a", "b"} {
			persistPlaylist(t, repo, playlist(id, id, createdAt))
		}

		// Act
		got, err := repo.ListAll(context.Background())

		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"a", "b", "c"}, playlistIDs(got))
	})

	t.Run("should continue after the cursor position", func(t *testing.T) {
		repo := NewRepository(testkit.NewDatabase(t))
		persistPlaylist(t, repo, playlist("a", "A", createdAt))
		persistPlaylist(t, repo, playlist("b", "B", createdAt))
		persistPlaylist(t, repo, playlist("c", "C", createdAt))

		first, err := repo.List(context.Background(), nil, 1)
		require.NoError(t, err)
		rest, err := repo.List(context.Background(), &repository.PlaylistListCursor{CreatedAt: createdAt.UnixNano(), ID: first[0].ID}, 2)

		require.NoError(t, err)
		require.Equal(t, []string{"a"}, playlistIDs(first))
		require.Equal(t, []string{"b", "c"}, playlistIDs(rest))
	})
}

func TestSave(t *testing.T) {
	t.Run("should persist name, description, cover, and track membership", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "a")
		insertTrack(t, pool, "b")
		cover := insertFile(t, pool, "cover-file")
		stored := playlist("mix", "Mix", createdAt)
		persistPlaylist(t, repo, stored)
		description := "Updated"
		stored.Name = "Focus"
		stored.Description = &description
		stored.CoverFileID = cover
		stored.TrackIDs = []string{"b", "a"}
		stored.UpdatedAt = createdAt.Add(time.Hour)

		// Act
		err := repo.Save(ctx, stored)

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, stored.ID)
		require.NoError(t, err)
		require.Equal(t, "Focus", got.Name)
		require.Equal(t, stored.Description, got.Description)
		require.Equal(t, cover, got.CoverFileID)
		require.Equal(t, []string{"b", "a"}, got.TrackIDs)
		require.Equal(t, stored.UpdatedAt.UnixNano(), got.UpdatedAt.UnixNano())
	})

	t.Run("should keep a track in a playlist only once", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "a")
		stored := playlist("mix", "Mix", createdAt, "a")
		persistPlaylist(t, repo, stored)
		stored.TrackIDs = []string{"a"}

		// Act
		err := repo.Save(ctx, stored)

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, stored.ID)
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, got.TrackIDs)
		_, err = pool.Exec(`INSERT INTO playlist_tracks(playlist_id,track_id,position,added_at) VALUES(?,?,?,?)`, "mix", "a", 1, 1)
		require.Error(t, err)
	})

	t.Run("should reject an unknown cover file", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		stored := playlist("mix", "Mix", createdAt)
		persistPlaylist(t, repo, stored)
		missing := "missing-file"
		stored.CoverFileID = &missing

		// Act
		err := repo.Save(ctx, stored)

		// Assert
		require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
	})

	t.Run("should reject an unknown track", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		repo := NewRepository(testkit.NewDatabase(t))
		stored := playlist("mix", "Mix", createdAt)
		persistPlaylist(t, repo, stored)
		stored.TrackIDs = []string{"missing"}

		// Act
		err := repo.Save(ctx, stored)

		// Assert
		require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
	})
}

func TestDelete(t *testing.T) {
	t.Run("should remove only the given playlist and its tracks", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "a")
		removed := playlist("removed", "Removed", createdAt, "a")
		kept := playlist("kept", "Kept", createdAt.Add(time.Hour), "a")
		persistPlaylist(t, repo, removed)
		persistPlaylist(t, repo, kept)

		// Act
		err := repo.Delete(ctx, removed.ID)

		// Assert
		require.NoError(t, err)
		_, err = repo.Get(ctx, removed.ID)
		requireCode(t, err, apperr.ResourceNotFound)
		got, err := repo.Get(ctx, kept.ID)
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, got.TrackIDs)
		var remaining int
		require.NoError(t, pool.QueryRow(`SELECT COUNT(*) FROM playlist_tracks WHERE playlist_id = ?`, removed.ID).Scan(&remaining))
		require.Zero(t, remaining)
	})

	t.Run("should return not found when the playlist does not exist", func(t *testing.T) {
		// Arrange
		repo := NewRepository(testkit.NewDatabase(t))

		// Act
		err := repo.Delete(context.Background(), "missing")

		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})

	t.Run("should drop membership when a track is deleted", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		repo := NewRepository(pool)
		insertTrack(t, pool, "kept")
		insertTrack(t, pool, "removed")
		stored := playlist("mix", "Mix", createdAt, "kept", "removed")
		persistPlaylist(t, repo, stored)

		// Act
		_, err := pool.Exec(`DELETE FROM tracks WHERE id = ?`, "removed")

		// Assert
		require.NoError(t, err)
		got, err := repo.Get(ctx, stored.ID)
		require.NoError(t, err)
		require.Equal(t, []string{"kept"}, got.TrackIDs)
	})
}

func TestPlaylistPersistsAfterReopeningTheDatabase(t *testing.T) {
	// Arrange
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "playlist.db")
	pool, err := database.NewPool(ctx, path)
	require.NoError(t, err)
	testkit.Migrate(t, pool.DB)
	repo := NewRepository(pool)
	insertTrack(t, pool, "a")
	cover := insertFile(t, pool, "cover-file")
	stored := playlist("mix", "Mix", createdAt, "a")
	stored.CoverFileID = cover
	persistPlaylist(t, repo, stored)
	require.NoError(t, pool.Close())

	// Act
	pool, err = database.NewPool(ctx, path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	got, err := NewRepository(pool).Get(ctx, stored.ID)

	// Assert
	require.NoError(t, err)
	require.Equal(t, stored.ID, got.ID)
	require.Equal(t, stored.Name, got.Name)
	require.Equal(t, cover, got.CoverFileID)
	require.Equal(t, []string{"a"}, got.TrackIDs)
}
