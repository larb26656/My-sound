package service_test

import (
	"context"
	"testing"

	libraryapi "github.com/larb26656/My-sound/backend/internal/modules/library/api"
	librarymocks "github.com/larb26656/My-sound/backend/internal/modules/library/api/mocks"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGet(t *testing.T) {
	t.Run("KeepsPlaylistOrder", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		ids := []string{"b", "a", "c"}
		tracks := librarymocks.NewMockPlaylistTracks(gomock.NewController(t))
		trackData := make([]libraryapi.PlaylistTrack, 0, len(ids))
		for _, id := range ids {
			track := libraryapi.PlaylistTrack{ID: id, Title: id, Artist: "Artist", DurationSeconds: 120, State: "ready"}
			trackData = append(trackData, track)
			tracks.EXPECT().PlaylistTracks(gomock.Any(), []string{id}).Return([]libraryapi.PlaylistTrack{track}, nil)
			_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,120,'ready',1,1)`, id, id, id)
			require.NoError(t, err)
		}
		tracks.EXPECT().PlaylistTracks(gomock.Any(), ids).Return(trackData, nil)
		svc := service.New(playlistsqlite.NewRepository(pool), tracks, nil, pool)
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
