package mcp_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	trackhttp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/http"
	trackmcp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/mcp"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

type trackMCPFixture struct {
	t       *testing.T
	pool    *database.Pool
	store   *filelocal.Store
	session *mcp.ClientSession
	svc     *tracksvc.Service
}

func newTrackMCP(t *testing.T) trackMCPFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	fileRepo := filesqlite.NewRepository(pool)
	buckets := map[string]bool{"public": true, "private": false}
	store, err := filelocal.NewWithLookups(t.TempDir(), filelocal.LookupFromRepository(fileRepo, buckets), filelocal.LocationLookupFromRepository(fileRepo, buckets), "")
	require.NoError(t, err)
	files, err := filesvc.New(fileRepo, store, filesvc.Config{Buckets: buckets})
	require.NoError(t, err)
	svc := tracksvc.New(tracksqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), files, pool)

	server := mcp.NewServer(&mcp.Implementation{Name: "track-test", Version: "v1"}, nil)
	trackmcp.NewHandler(svc).RegisterTools(server)
	client := mcp.NewClient(&mcp.Implementation{Name: "track-client", Version: "v1"}, nil)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, serverSession.Close()) })
	session, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close()) })
	return trackMCPFixture{t: t, pool: pool, store: store, session: session, svc: svc}
}

func (f trackMCPFixture) call(name string, args any) *mcp.CallToolResult {
	f.t.Helper()
	result, err := f.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(f.t, err)
	return result
}

func (f trackMCPFixture) put(rawURL string, body []byte) {
	f.t.Helper()
	parsed, err := url.Parse(rawURL)
	require.NoError(f.t, err)
	path := parsed.RequestURI()
	rec := httptest.NewRecorder()
	f.store.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, path, bytes.NewReader(body)))
	require.Equal(f.t, http.StatusCreated, rec.Code, rec.Body.String())
}

func TestRegisterTools(t *testing.T) {
	t.Run("should register the track tools", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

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
		require.ElementsMatch(t, []string{"create_track", "start_track_audio_upload", "confirm_track_audio_upload", "get_track_transcript", "put_track_transcript", "get_track_note", "put_track_note"}, names)
		require.ElementsMatch(t, []any{"title", "artist"}, required["create_track"])
		require.ElementsMatch(t, []any{"track_id", "filename"}, required["start_track_audio_upload"])
		require.ElementsMatch(t, []any{"track_id", "file_id"}, required["confirm_track_audio_upload"])
		require.ElementsMatch(t, []any{"track_id"}, required["get_track_transcript"])
		require.ElementsMatch(t, []any{"track_id", "revision", "segments"}, required["put_track_transcript"])
	})
}

func TestTranscriptTools(t *testing.T) {
	f := newTrackMCP(t)
	created := f.call("create_track", map[string]string{"title": "Song", "artist": "Artist"})
	trackID := created.StructuredContent.(map[string]any)["track_id"].(string)
	segments := []map[string]any{{"id": "one", "text": "Hello", "startMs": 0, "endMs": 500}}
	args := map[string]any{"track_id": trackID, "revision": 0, "segments": segments}

	require.True(t, f.call("put_track_transcript", args).IsError)
	started := f.call("start_track_audio_upload", map[string]string{"track_id": trackID, "filename": "song.wav"})
	upload := started.StructuredContent.(map[string]any)
	f.put(upload["upload_url"].(string), testkit.ValidWAV())
	require.False(t, f.call("confirm_track_audio_upload", map[string]string{"track_id": trackID, "file_id": upload["file_id"].(string)}).IsError)

	saved := f.call("put_track_transcript", args)
	require.False(t, saved.IsError, saved.Content)
	read := f.call("get_track_transcript", map[string]string{"track_id": trackID})
	require.False(t, read.IsError, read.Content)
	content := read.StructuredContent.(map[string]any)
	require.Equal(t, trackID, content["trackId"])
	require.Equal(t, true, content["audioBindingCurrent"])
	require.Len(t, content["segments"], 1)
	args["revision"] = content["revision"]
	args["segments"] = []map[string]any{{"id": "two", "text": "Updated"}}
	updated := f.call("put_track_transcript", args)
	require.False(t, updated.IsError, updated.Content)
	args["segments"] = segments
	require.True(t, f.call("put_track_transcript", args).IsError)
	require.True(t, f.call("put_track_transcript", map[string]any{"track_id": trackID, "segments": segments}).IsError)
}

func TestCreateTrack(t *testing.T) {
	t.Run("should create a draft track", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("create_track", map[string]string{"title": "Song", "artist": "Artist"})

		// Assert
		require.False(t, result.IsError)
		content := result.StructuredContent.(map[string]any)
		require.NotEmpty(t, content["track_id"])
		require.Equal(t, "Song", content["title"])
		require.Equal(t, "Artist", content["artist"])
		require.Equal(t, "draft", content["state"])
		got, err := f.svc.GetByID(context.Background(), content["track_id"].(string))
		require.NoError(t, err)
		require.Equal(t, "Song", got.Title)
	})

	t.Run("should reject missing required arguments", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("create_track", map[string]string{"title": "Song"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})

	t.Run("should reject a blank title", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("create_track", map[string]string{"title": " ", "artist": "Artist"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})
}

func TestStartTrackAudioUpload(t *testing.T) {
	t.Run("should issue an upload URL for a draft track", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)
		created := f.call("create_track", map[string]string{"title": "Song", "artist": "Artist"})
		trackID := created.StructuredContent.(map[string]any)["track_id"].(string)

		// Act
		result := f.call("start_track_audio_upload", map[string]string{"track_id": trackID, "filename": "song.wav"})

		// Assert
		require.False(t, result.IsError)
		content := result.StructuredContent.(map[string]any)
		require.Equal(t, trackID, content["track_id"])
		require.NotEmpty(t, content["file_id"])
		require.NotEmpty(t, content["upload_url"])
		require.NotEmpty(t, content["expires_at"])
	})

	t.Run("should reject an unknown track", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("start_track_audio_upload", map[string]string{"track_id": "missing", "filename": "song.wav"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})

	t.Run("should reject missing required arguments", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("start_track_audio_upload", map[string]string{"track_id": "track"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})
}

func TestConfirmTrackAudioUpload(t *testing.T) {
	t.Run("should confirm uploaded audio and mark the track ready", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)
		created := f.call("create_track", map[string]string{"title": "Song", "artist": "Artist"})
		trackID := created.StructuredContent.(map[string]any)["track_id"].(string)
		started := f.call("start_track_audio_upload", map[string]string{"track_id": trackID, "filename": "song.wav"})
		upload := started.StructuredContent.(map[string]any)
		f.put(upload["upload_url"].(string), testkit.ValidWAV())

		// Act
		result := f.call("confirm_track_audio_upload", map[string]string{"track_id": trackID, "file_id": upload["file_id"].(string)})

		// Assert
		require.False(t, result.IsError, result.Content)
		content := result.StructuredContent.(map[string]any)
		require.Equal(t, trackID, content["track_id"])
		require.Equal(t, "ready", content["state"])
		require.Equal(t, "1", fmt.Sprint(content["duration_seconds"]))
	})

	t.Run("should reject confirmation before the file is uploaded", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)
		created := f.call("create_track", map[string]string{"title": "Song", "artist": "Artist"})
		trackID := created.StructuredContent.(map[string]any)["track_id"].(string)
		started := f.call("start_track_audio_upload", map[string]string{"track_id": trackID, "filename": "song.wav"})
		fileID := started.StructuredContent.(map[string]any)["file_id"].(string)

		// Act
		result := f.call("confirm_track_audio_upload", map[string]string{"track_id": trackID, "file_id": fileID})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})

	t.Run("should reject missing required arguments", func(t *testing.T) {
		// Arrange
		f := newTrackMCP(t)

		// Act
		result := f.call("confirm_track_audio_upload", map[string]string{"track_id": "track"})

		// Assert
		require.True(t, result.IsError)
		require.NotEmpty(t, result.Content)
	})
}

func TestNoteToolsShareTrackStorage(t *testing.T) {
	f := newTrackMCP(t)
	track, err := f.svc.Create(context.Background(), tracksvc.CreateTrackInput{Title: "Song", Artist: "Artist"})
	require.NoError(t, err)
	result := f.call("put_track_note", map[string]string{"track_id": track.ID, "content": "# First"})
	require.False(t, result.IsError)
	note, err := f.svc.GetNote(context.Background(), track.ID)
	require.NoError(t, err)
	require.Equal(t, "# First", note.Content)
	router := httpx.NewRouter()
	trackhttp.NewHandler(f.svc).RegisterRoutes(router.Group("/api/v1/tracks"))
	path := "/api/v1/tracks/" + track.ID + "/note"
	read := testkit.DecodeSuccess[tracksvc.Note](t, testkit.Request(t, router, http.MethodGet, path, nil, http.StatusOK))
	require.Equal(t, "# First", read.Content)
	testkit.Request(t, router, http.MethodPut, path, map[string]string{"content": "Replacement"}, http.StatusOK)
	result = f.call("get_track_note", map[string]string{"track_id": track.ID})
	require.False(t, result.IsError)
	require.Equal(t, "Replacement", result.StructuredContent.(map[string]any)["content"])
	result = f.call("put_track_note", map[string]string{"track_id": track.ID, "content": ""})
	require.False(t, result.IsError)
	note, err = f.svc.GetNote(context.Background(), track.ID)
	require.NoError(t, err)
	require.Empty(t, note.Content)
	require.True(t, f.call("get_track_note", map[string]string{"track_id": "missing"}).IsError)
}
