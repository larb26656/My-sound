package mcp_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionmcp "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/mcp"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	collectionsvc "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type collectionMCPFixture struct {
	t       *testing.T
	pool    *database.Pool
	session *mcp.ClientSession
	svc     *collectionsvc.Service
}

func newCollectionMCP(t *testing.T) collectionMCPFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	fileRepo := filesqlite.NewRepository(pool)
	buckets := map[string]bool{"public": true, "private": false}
	store, err := filelocal.NewWithLookups(t.TempDir(), filelocal.LookupFromRepository(fileRepo, buckets), filelocal.LocationLookupFromRepository(fileRepo, buckets), "")
	require.NoError(t, err)
	files, err := filesvc.New(fileRepo, store, filesvc.Config{
		Buckets:    buckets,
		Validators: map[string]filesvc.Validator{"cover-webp": filesvc.ValidateCover},
	})
	require.NoError(t, err)
	tracks := tracksvc.New(tracksqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), nil, nil)
	svc := collectionsvc.New(collectionsqlite.NewRepository(pool), tracks, files, pool)

	server := mcp.NewServer(&mcp.Implementation{Name: "collection-test", Version: "v1"}, nil)
	collectionmcp.NewHandler(svc).RegisterTools(server)
	client := mcp.NewClient(&mcp.Implementation{Name: "collection-client", Version: "v1"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, serverSession.Close()) })
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close()) })
	return collectionMCPFixture{t: t, pool: pool, session: session, svc: svc}
}

func (f collectionMCPFixture) collection(name string) string {
	f.t.Helper()
	return f.collectionOfType(name, "album")
}

func (f collectionMCPFixture) collectionOfType(name, kind string) string {
	f.t.Helper()
	created, err := f.svc.Create(context.Background(), collectionsvc.CreateCollectionInput{Name: name, Type: model.Type(kind)})
	require.NoError(f.t, err)
	return created.ID
}

func (f collectionMCPFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	_, err := f.pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(f.t, err)
	_, err = f.pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	require.NoError(f.t, err)
	return id
}

func (f collectionMCPFixture) memberIDs(collectionID string) []string {
	f.t.Helper()
	detail, err := f.svc.GetDetail(context.Background(), collectionID, collectionsvc.TrackSort{})
	require.NoError(f.t, err)
	ids := make([]string, 0, len(detail.Tracks))
	for _, member := range detail.Tracks {
		ids = append(ids, member.Track.ID)
	}
	return ids
}

func (f collectionMCPFixture) call(name string, args any) *mcp.CallToolResult {
	f.t.Helper()
	result, err := f.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(f.t, err)
	return result
}

func TestRegisterTools(t *testing.T) {
	t.Run("should register the collection tools", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)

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
		require.ElementsMatch(t, []string{"list_collections", "add_track_to_collection"}, names)
		require.ElementsMatch(t, []any{"collection_id", "track_id"}, required["add_track_to_collection"])
	})
}

func TestListCollections(t *testing.T) {
	t.Run("should return an empty list when none exist", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)

		// Act
		result := f.call("list_collections", map[string]string{})

		// Assert
		require.False(t, result.IsError)
		require.Empty(t, result.StructuredContent)
	})

	t.Run("should return collection IDs, names, and types", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)
		album := f.collection("Night Drive")
		show := f.collectionOfType("Night Talk", "show")

		// Act
		result := f.call("list_collections", map[string]string{})

		// Assert
		require.False(t, result.IsError)
		listed := result.StructuredContent.([]any)
		require.Len(t, listed, 2)
		got := map[string]map[string]any{}
		for _, item := range listed {
			collection := item.(map[string]any)
			got[collection["collection_id"].(string)] = collection
		}
		require.Equal(t, "Night Drive", got[album]["name"])
		require.Equal(t, "album", got[album]["type"])
		require.Equal(t, "Night Talk", got[show]["name"])
		require.Equal(t, "show", got[show]["type"])
	})
}

func TestAddTrackToCollection(t *testing.T) {
	t.Run("should add a ready track", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)
		collection, track := f.collection("Night Drive"), f.track("Opening")

		// Act
		result := f.call("add_track_to_collection", map[string]string{"collection_id": collection, "track_id": track})

		// Assert
		require.False(t, result.IsError)
		require.Equal(t, true, result.StructuredContent.(map[string]any)["added"])
		require.Equal(t, collection, result.StructuredContent.(map[string]any)["collection_id"])
		require.Equal(t, track, result.StructuredContent.(map[string]any)["track_id"])
		require.Equal(t, []string{track}, f.memberIDs(collection))
	})

	t.Run("should reject an implicit move and keep the current membership", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)
		from, to, track := f.collection("First"), f.collection("Second"), f.track("Opening")
		require.False(t, f.call("add_track_to_collection", map[string]string{"collection_id": from, "track_id": track}).IsError)

		// Act
		result := f.call("add_track_to_collection", map[string]string{"collection_id": to, "track_id": track})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
		require.Equal(t, []string{track}, f.memberIDs(from))
		require.Empty(t, f.memberIDs(to))
	})

	t.Run("should move a track when the current collection is named", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)
		from, to, track := f.collection("First"), f.collection("Second"), f.track("Opening")
		require.False(t, f.call("add_track_to_collection", map[string]string{"collection_id": from, "track_id": track}).IsError)

		// Act
		result := f.call("add_track_to_collection", map[string]string{"collection_id": to, "track_id": track, "move_from_collection_id": from})

		// Assert
		require.False(t, result.IsError)
		require.Equal(t, true, result.StructuredContent.(map[string]any)["added"])
		require.Empty(t, f.memberIDs(from))
		require.Equal(t, []string{track}, f.memberIDs(to))
	})

	t.Run("should reject missing required arguments", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)

		// Act
		result := f.call("add_track_to_collection", map[string]string{"collection_id": "album"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})

	t.Run("should reject an unknown track", func(t *testing.T) {
		// Arrange
		f := newCollectionMCP(t)
		collection := f.collection("Night Drive")

		// Act
		result := f.call("add_track_to_collection", map[string]string{"collection_id": collection, "track_id": "missing"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
		require.Empty(t, f.memberIDs(collection))
	})
}
