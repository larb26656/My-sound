package service_test

import (
	"context"
	"testing"

	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestGet(t *testing.T) {
	t.Run("KeepsPlaylistOrder", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), nil, pool)
		svc := service.New(playlistsqlite.NewRepository(pool), library, pool)
		playlist, err := svc.Create(ctx, "Mix", nil)
		require.NoError(t, err)
		ids := []string{"b", "a", "c"}
		for _, id := range ids {
			_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
			require.NoError(t, err)
			_, err = pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, id, id, id)
			require.NoError(t, err)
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
