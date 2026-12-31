package service_test

import (
	"testing"

	filemocks "github.com/larb26656/My-sound/backend/internal/modules/file/api/mocks"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestPlaylistResolvesLibraryCollectionCover(t *testing.T) {
	pool := testkit.NewDatabase(t)
	for _, id := range []string{"audio", "cover"} {
		_, err := pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'public',?,?,'[]',100,1,1)`, id, id, id)
		require.NoError(t, err)
	}
	_, err := pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES('track','Song','Artist','audio',120,'ready',1,1,'audio')`)
	require.NoError(t, err)
	_, err = pool.Exec(`INSERT INTO collections(id,name,type,created_at,updated_at,cover_file_id) VALUES('album','Album','album',1,1,'cover')`)
	require.NoError(t, err)
	_, err = pool.Exec(`INSERT INTO collection_tracks(track_id,collection_id,position,added_at) VALUES('track','album',0,1)`)
	require.NoError(t, err)
	files := filemocks.NewMockFiles(gomock.NewController(t))
	url := "/cover.webp"
	files.EXPECT().CoverURL(gomock.Any(), gomock.Any()).Return(&url, nil).Times(2)
	library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), files, pool)
	svc := service.New(playlistsqlite.NewRepository(pool), library, nil, pool)
	playlist, err := svc.Create(t.Context(), "Mix", nil)
	require.NoError(t, err)
	_, err = svc.Add(t.Context(), playlist.ID, "track")
	require.NoError(t, err)
	detail, err := svc.Get(t.Context(), playlist.ID)
	require.NoError(t, err)
	require.Len(t, detail.Tracks, 1)
	require.Equal(t, "track", detail.Tracks[0].ID)
	require.Equal(t, &url, detail.Tracks[0].DisplayCoverURL)
	require.Nil(t, detail.Tracks[0].CoverURL)
	require.Equal(t, "album", detail.Tracks[0].Collection.ID)
}
