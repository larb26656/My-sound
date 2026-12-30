package service_test

import (
	"context"
	"testing"

	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type stubPlaylistTracks struct {
	tracks map[string]libraryapi.PlaylistTrack
}

func (s stubPlaylistTracks) PlaylistTracks(_ context.Context, ids []string) ([]libraryapi.PlaylistTrack, error) {
	result := make([]libraryapi.PlaylistTrack, 0, len(ids))
	for _, id := range ids {
		track, ok := s.tracks[id]
		if !ok {
			return nil, apperr.ResourceNotFound.New("Track not found")
		}
		result = append(result, track)
	}
	return result, nil
}

func TestGet(t *testing.T) {
	t.Run("KeepsPlaylistOrder", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		ids := []string{"b", "a", "c"}
		tracks := stubPlaylistTracks{tracks: map[string]libraryapi.PlaylistTrack{}}
		for _, id := range ids {
			tracks.tracks[id] = libraryapi.PlaylistTrack{ID: id, Title: id, Artist: "Artist", DurationSeconds: 120, State: "ready"}
			_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,120,'ready',1,1)`, id, id, id)
			require.NoError(t, err)
		}
		svc := service.New(playlistsqlite.NewRepository(pool), tracks, pool)
		playlist, err := svc.Create(ctx, "Mix", nil)
		require.NoError(t, err)
		for _, id := range ids {
			_, err = svc.Add(ctx, playlist.ID, id)
			require.NoError(t, err)
		}

		// Act
		detail, err := svc.Get(ctx, playlist.ID)

		// Assert
		require.NoError(t, err)
		got := []string{}
		for _, track := range detail.Tracks {
			got = append(got, track.ID)
		}
		require.Equal(t, ids, got)
	})
}
