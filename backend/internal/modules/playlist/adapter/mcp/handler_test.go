package mcp_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	playlistmcp "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/mcp"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type playlistMCPFixture struct {
	t       *testing.T
	pool    *database.Pool
	session *mcp.ClientSession
	svc     *service.Service
}

func newPlaylistMCP(t *testing.T) playlistMCPFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), nil, pool)
	svc := service.New(playlistsqlite.NewRepository(pool), library, nil, pool)

	server := mcp.NewServer(&mcp.Implementation{Name: "playlist-test", Version: "v1"}, nil)
	playlistmcp.NewHandler(svc).RegisterTools(server)
	client := mcp.NewClient(&mcp.Implementation{Name: "playlist-client", Version: "v1"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, serverSession.Close()) })
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close()) })
	return playlistMCPFixture{t: t, pool: pool, session: session, svc: svc}
}

func (f playlistMCPFixture) playlist(name string) string {
	f.t.Helper()
	created, err := f.svc.Create(context.Background(), name, nil)
	require.NoError(f.t, err)
	return created.ID
}

func (f playlistMCPFixture) track(title, state string) string {
	f.t.Helper()
	id := uuid.NewString()
	if state == "ready" {
		_, err := f.pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'private',?,?,'[]',100,1,1)`, id, id, id)
		require.NoError(f.t, err)
		_, err = f.pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
		require.NoError(f.t, err)
		return id
	}
	_, err := f.pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,120,?,1,1)`, id, title, id, state)
	require.NoError(f.t, err)
	return id
}

func (f playlistMCPFixture) call(name string, args any) *mcp.CallToolResult {
	f.t.Helper()
	result, err := f.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(f.t, err)
	return result
}

func TestRegisterTools(t *testing.T) {
	t.Run("should register the playlist tools", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)

		// Act
		listed, err := f.session.ListTools(context.Background(), nil)

		// Assert
		require.NoError(t, err)
		names := make([]string, 0, len(listed.Tools))
		required := map[string][]any{}
		for _, tool := range listed.Tools {
			names = append(names, tool.Name)
			schema, ok := tool.InputSchema.(map[string]any)
			require.True(t, ok)
			if schema["required"] != nil {
				required[tool.Name] = schema["required"].([]any)
			}
		}
		require.ElementsMatch(t, []string{"list_playlists", "add_track_to_playlist"}, names)
		require.ElementsMatch(t, []any{"playlist_id", "track_id"}, required["add_track_to_playlist"])
	})
}

func TestListPlaylists(t *testing.T) {
	t.Run("should return an empty list when none exist", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)

		// Act
		result := f.call("list_playlists", map[string]string{})

		// Assert
		require.False(t, result.IsError)
		require.Empty(t, result.StructuredContent)
	})

	t.Run("should return playlist IDs and names", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)
		id := f.playlist("Mix")

		// Act
		result := f.call("list_playlists", map[string]string{})

		// Assert
		require.False(t, result.IsError)
		listed := result.StructuredContent.([]any)
		require.Len(t, listed, 1)
		item := listed[0].(map[string]any)
		require.Equal(t, id, item["playlist_id"])
		require.Equal(t, "Mix", item["name"])
	})
}

func TestAddTrackToPlaylist(t *testing.T) {
	t.Run("should add a ready track", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)
		playlist, track := f.playlist("Mix"), f.track("Song", "ready")

		// Act
		result := f.call("add_track_to_playlist", map[string]string{"playlist_id": playlist, "track_id": track})

		// Assert
		require.False(t, result.IsError)
		require.Equal(t, true, result.StructuredContent.(map[string]any)["added"])
		require.Equal(t, playlist, result.StructuredContent.(map[string]any)["playlist_id"])
		require.Equal(t, track, result.StructuredContent.(map[string]any)["track_id"])
		got, err := f.svc.Get(context.Background(), playlist)
		require.NoError(t, err)
		require.Equal(t, []string{track}, got.Playlist.TrackIDs)
	})

	t.Run("should reject a track that is not ready", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)
		playlist, track := f.playlist("Mix"), f.track("Draft", "draft")

		// Act
		result := f.call("add_track_to_playlist", map[string]string{"playlist_id": playlist, "track_id": track})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
		got, err := f.svc.Get(context.Background(), playlist)
		require.NoError(t, err)
		require.Empty(t, got.Playlist.TrackIDs)
	})

	t.Run("should reject missing required arguments", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)

		// Act
		result := f.call("add_track_to_playlist", map[string]string{"playlist_id": "mix"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})

	t.Run("should reject an unknown track", func(t *testing.T) {
		// Arrange
		f := newPlaylistMCP(t)
		playlist := f.playlist("Mix")

		// Act
		result := f.call("add_track_to_playlist", map[string]string{"playlist_id": playlist, "track_id": "missing"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})
}
