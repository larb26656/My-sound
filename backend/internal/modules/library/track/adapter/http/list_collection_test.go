package http_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	collectiondomain "github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	trackhttp "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/http"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type trackCollectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type trackMembershipData struct {
	ID         string               `json:"id"`
	Collection *trackCollectionData `json:"collection"`
}

type trackListFixture struct {
	t           *testing.T
	pool        *database.Pool
	router      *gin.Engine
	collections *collectionsqlite.Repository
}

func newTrackListFixture(t *testing.T) trackListFixture {
	t.Helper()
	pool := testkit.NewDatabase(t)
	router := httpx.NewRouter()
	trackhttp.NewHandler(service.New(tracksqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool))).RegisterRoutes(router.Group("/api/v1/tracks"))
	return trackListFixture{t: t, pool: pool, router: router, collections: collectionsqlite.NewRepository(pool)}
}

func (f trackListFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.pool.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f trackListFixture) collection(id, name string) *collectiondomain.Collection {
	f.t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	collection, err := collectiondomain.RestoreCollection(collectiondomain.StoredCollection{
		ID: id, Name: name, Type: collectiondomain.Album, CreatedAt: now, UpdatedAt: now,
	})
	require.NoError(f.t, err)
	require.NoError(f.t, f.collections.Create(context.Background(), collection))
	return collection
}

func (f trackListFixture) track(id, title string, createdAt int64) {
	f.t.Helper()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',?,?,?)`, id, title, id, createdAt, createdAt, id)
}

func (f trackListFixture) member(collectionID, trackID string) {
	f.t.Helper()
	membership, err := collectiondomain.RestoreMembership(collectiondomain.StoredMembership{
		TrackID: trackID, CollectionID: collectionID, Position: 0, AddedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(f.t, err)
	require.NoError(f.t, f.collections.AddMembership(context.Background(), membership))
}

func TestListTracksWithCollection(t *testing.T) {
	t.Run("should paginate newest first and keep the collection", func(t *testing.T) {
		// Arrange
		f := newTrackListFixture(t)
		album := f.collection("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "Night Drive")
		older, member, newest := "11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222", "33333333-3333-3333-3333-333333333333"
		f.track(older, "Older", 1)
		f.track(member, "Member", 2)
		f.track(newest, "Newest", 3)
		f.member(album.ID(), member)
		wantMember := &trackCollectionData{ID: album.ID(), Name: "Night Drive", Type: "album"}

		// Act
		first := testkit.Decode[struct {
			Data []trackMembershipData `json:"data"`
			Meta struct {
				NextCursor string `json:"nextCursor"`
			} `json:"meta"`
		}](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks?pageSize=1", nil, http.StatusOK))
		second := testkit.Decode[struct {
			Data []trackMembershipData `json:"data"`
			Meta struct {
				NextCursor string `json:"nextCursor"`
			} `json:"meta"`
		}](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks?pageSize=1&cursor="+first.Meta.NextCursor, nil, http.StatusOK))
		third := testkit.Decode[struct {
			Data []trackMembershipData `json:"data"`
			Meta struct {
				NextCursor string `json:"nextCursor"`
			} `json:"meta"`
		}](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks?pageSize=1&cursor="+second.Meta.NextCursor, nil, http.StatusOK))

		// Assert
		require.Equal(t, []trackMembershipData{{ID: newest}}, first.Data)
		require.NotEmpty(t, first.Meta.NextCursor)
		require.Equal(t, []trackMembershipData{{ID: member, Collection: wantMember}}, second.Data)
		require.NotEmpty(t, second.Meta.NextCursor)
		require.Equal(t, []trackMembershipData{{ID: older}}, third.Data)
		require.Empty(t, third.Meta.NextCursor)
	})

	t.Run("should break creation time ties by track ID", func(t *testing.T) {
		// Arrange
		f := newTrackListFixture(t)
		album := f.collection("album", "Night Drive")
		later, earlier := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
		f.track(later, "Later", 5)
		f.track(earlier, "Earlier", 5)
		f.member(album.ID(), later)
		want := &trackCollectionData{ID: album.ID(), Name: "Night Drive", Type: "album"}

		// Act
		listed := testkit.DecodeSuccess[[]trackMembershipData](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))

		// Assert
		require.Equal(t, []trackMembershipData{{ID: earlier}, {ID: later, Collection: want}}, listed)
	})
}

func TestTrackCollection(t *testing.T) {
	t.Run("should be null for a track without a collection", func(t *testing.T) {
		// Arrange
		router := newTrackRouter(t)

		// Act
		created := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, router, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Solo", "artist": "Artist"}, http.StatusCreated))

		// Assert
		require.Contains(t, created, "collection")
		require.Nil(t, created["collection"])
	})

	t.Run("should report the current collection in responses", func(t *testing.T) {
		// Arrange
		f := newTrackListFixture(t)
		album := f.collection("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "Night Drive")
		member, solo := "22222222-2222-2222-2222-222222222222", "33333333-3333-3333-3333-333333333333"
		f.track(member, "Opening", 1)
		f.track(solo, "Solo", 2)
		f.member(album.ID(), member)
		want := &trackCollectionData{ID: album.ID(), Name: "Night Drive", Type: "album"}
		path := "/api/v1/tracks/" + member

		// Act
		got := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.router, http.MethodGet, path, nil, http.StatusOK))
		edited := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.router, http.MethodPut, path+"/metadata", map[string]any{"title": "New", "artist": "Artist"}, http.StatusOK))
		listed := testkit.DecodeSuccess[[]trackMembershipData](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))

		// Assert
		require.Equal(t, want, got.Collection)
		require.Equal(t, want, edited.Collection)
		require.ElementsMatch(t, []trackMembershipData{{ID: member, Collection: want}, {ID: solo}}, listed)
	})

	t.Run("should be null after removal", func(t *testing.T) {
		// Arrange
		f := newTrackListFixture(t)
		album := f.collection("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "Night Drive")
		member := "22222222-2222-2222-2222-222222222222"
		f.track(member, "Opening", 1)
		f.member(album.ID(), member)
		require.NoError(t, f.collections.RemoveMembership(context.Background(), album.ID(), member))

		// Act
		got := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.router, http.MethodGet, "/api/v1/tracks/"+member, nil, http.StatusOK))

		// Assert
		require.Contains(t, got, "collection")
		require.Nil(t, got["collection"])
	})
}
