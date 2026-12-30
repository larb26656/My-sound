package service_test

import (
	"context"
	"testing"

	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	trackservice "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/track/api"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type countingMemberships struct{ lookups [][]string }

func (c *countingMemberships) MembershipsForTracks(_ context.Context, ids []string) (map[string]trackapi.CollectionMembership, error) {
	c.lookups = append(c.lookups, ids)
	return nil, nil
}

func TestGet(t *testing.T) {
	t.Run("ResolvesMembershipWithOneLookup", func(t *testing.T) {
		// Arrange
		ctx := context.Background()
		pool := testkit.NewDatabase(t)
		memberships := &countingMemberships{}
		svc := service.New(playlistsqlite.NewRepository(pool), trackservice.New(tracksqlite.NewRepository(pool)).WithCollections(memberships), pool)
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
		memberships.lookups = nil

		// Act
		detail, err := svc.Get(ctx, playlist.ID)

		// Assert
		require.NoError(t, err)
		require.Len(t, memberships.lookups, 1)
		require.ElementsMatch(t, ids, memberships.lookups[0])
		got := []string{}
		for _, track := range detail.Tracks {
			got = append(got, track.ID)
		}
		require.Equal(t, ids, got)
	})
}
