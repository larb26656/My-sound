package http_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionhttp "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/http"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	collectionsvc "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	httpx "github.com/larb26656/My-sound/backend/internal/platform/http"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const collectionsPath = "/api/v1/collections"

type collectionData struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Type        string  `json:"type"`
	CoverURL    *string `json:"cover_url"`
}

type collectionPage struct {
	Data []collectionData `json:"data"`
	Meta struct {
		PageSize   int    `json:"pageSize"`
		NextCursor string `json:"nextCursor"`
	} `json:"meta"`
}

type collectionHTTPFixture struct {
	t      *testing.T
	pool   *database.Pool
	router *gin.Engine
	repo   *collectionsqlite.Repository
}

func newCollectionRouter(t *testing.T) collectionHTTPFixture {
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
	repo := collectionsqlite.NewRepository(pool)
	router := httpx.NewRouter()
	collectionhttp.NewHandler(collectionsvc.New(repo, tracks, files, pool)).RegisterRoutes(router.Group(collectionsPath))
	return collectionHTTPFixture{t: t, pool: pool, router: router, repo: repo}
}

func createCollection(t *testing.T, api http.Handler, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusCreated))
}

func getCollection(t *testing.T, api http.Handler, id string) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/"+id, nil, http.StatusOK))
}

func listCollections(t *testing.T, api http.Handler) []collectionData {
	t.Helper()
	return testkit.DecodeSuccess[[]collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath, nil, http.StatusOK))
}

func editCollection(t *testing.T, api http.Handler, id string, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/"+id, body, http.StatusOK))
}

func (f collectionHTTPFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.pool.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f collectionHTTPFixture) persistCollection(id, name string, createdAt time.Time) {
	f.t.Helper()
	collection := &model.Collection{
		ID: id, Name: name, Type: model.Album, CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	require.NoError(f.t, f.repo.Create(context.Background(), collection))
}

func (f collectionHTTPFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	return id
}

func (f collectionHTTPFixture) draftTrack(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,0,'draft',1,1)`, id, title, id)
	return id
}

func TestCreateCollection(t *testing.T) {
	for _, kind := range []string{"album", "show"} {
		t.Run("should save a "+kind+" and return its details", func(t *testing.T) {
			// Arrange
			api := newCollectionRouter(t).router

			// Act
			created := createCollection(t, api, map[string]any{"name": "  Night Drive ", "description": "Late songs", "type": kind})

			// Assert
			require.NotEmpty(t, created.ID)
			require.Equal(t, "Night Drive", created.Name)
			require.NotNil(t, created.Description)
			require.Equal(t, "Late songs", *created.Description)
			require.Equal(t, kind, created.Type)
			require.Nil(t, created.CoverURL)
		})
	}

	t.Run("should store a blank description as absent", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router

		// Act
		created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "  ", "type": "album"})

		// Assert
		require.Nil(t, created.Description)
	})

	invalid := map[string]map[string]any{
		"unknown type":           {"name": "Mix", "type": "general"},
		"missing type":           {"name": "Mix"},
		"blank name":             {"name": "  ", "type": "album"},
		"long name":              {"name": strings.Repeat("a", 201), "type": "album"},
		"long description":       {"name": "Mix", "description": strings.Repeat("a", 1001), "type": "show"},
		"non-string description": {"name": "Mix", "description": 1, "type": "show"},
	}
	for name, body := range invalid {
		t.Run("should reject "+name, func(t *testing.T) {
			// Arrange
			api := newCollectionRouter(t).router

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusBadRequest))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
			require.Empty(t, listCollections(t, api))
		})
	}
}

func TestGetCollection(t *testing.T) {
	t.Run("should return the persisted collection", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router
		created := createCollection(t, api, map[string]any{"name": "Weekly Talk", "description": "Interviews", "type": "show"})

		// Act
		got := getCollection(t, api, created.ID)

		// Assert
		require.Equal(t, created, got)
	})

	t.Run("should return not found when the collection does not exist", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router

		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/missing", nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}

func TestListCollections(t *testing.T) {
	t.Run("should return an empty list when none exist", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router

		// Act
		listed := listCollections(t, api)

		// Assert
		require.NotNil(t, listed)
		require.Empty(t, listed)
	})

	t.Run("should return the newest collections first", func(t *testing.T) {
		// Arrange
		fixture := newCollectionRouter(t)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		fixture.persistCollection("older", "Older", base)
		fixture.persistCollection("newer", "Newer", base.Add(time.Hour))

		// Act
		listed := listCollections(t, fixture.router)

		// Assert
		require.Equal(t, []string{"newer", "older"}, []string{listed[0].ID, listed[1].ID})
		require.Equal(t, "Newer", listed[0].Name)
		require.Equal(t, "Older", listed[1].Name)
	})

	t.Run("should return the next page when a cursor is supplied", func(t *testing.T) {
		api := newCollectionRouter(t).router
		older := createCollection(t, api, map[string]any{"name": "Older", "type": "album"})
		newer := createCollection(t, api, map[string]any{"name": "Newer", "type": "album"})

		one := testkit.Decode[collectionPage](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"?pageSize=1", nil, http.StatusOK))
		two := testkit.Decode[collectionPage](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		require.Len(t, one.Data, 1)
		require.Equal(t, newer.ID, one.Data[0].ID)
		require.NotEmpty(t, one.Meta.NextCursor)
		require.Len(t, two.Data, 1)
		require.Equal(t, older.ID, two.Data[0].ID)
		require.Empty(t, two.Meta.NextCursor)
	})
}

func TestEditCollection(t *testing.T) {
	t.Run("should persist the edited name, description, and type", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router
		created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})

		// Act
		edited := editCollection(t, api, created.ID, map[string]any{"name": " Night Talk ", "description": " Late interviews ", "type": "show"})

		// Assert
		description := "Late interviews"
		want := collectionData{ID: created.ID, Name: "Night Talk", Description: &description, Type: "show"}
		require.Equal(t, want, edited)
		require.Equal(t, want, getCollection(t, api, created.ID))
	})

	t.Run("should keep omitted fields", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router
		created := createCollection(t, api, map[string]any{"name": "Weekly Talk", "description": "Interviews", "type": "show"})

		// Act
		edited := editCollection(t, api, created.ID, map[string]any{"name": "Daily Talk"})

		// Assert
		want := created
		want.Name = "Daily Talk"
		require.Equal(t, want, edited)
		require.Equal(t, want, getCollection(t, api, created.ID))
	})

	for name, cleared := range map[string]any{"null": nil, "blank": "  "} {
		t.Run("should clear the description when "+name, func(t *testing.T) {
			// Arrange
			api := newCollectionRouter(t).router
			created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})

			// Act
			edited := editCollection(t, api, created.ID, map[string]any{"description": cleared})

			// Assert
			want := created
			want.Description = nil
			require.Equal(t, want, edited)
			require.Equal(t, want, getCollection(t, api, created.ID))
		})
	}

	t.Run("should record the update time and keep the creation time", func(t *testing.T) {
		// Arrange
		fixture := newCollectionRouter(t)
		album := createCollection(t, fixture.router, map[string]any{"name": "Night Drive", "type": "album"})
		fixture.exec(`UPDATE collections SET created_at = 0, updated_at = 0 WHERE id = ?`, album.ID)
		before := time.Now()

		// Act
		editCollection(t, fixture.router, album.ID, map[string]any{"name": "Morning Drive"})

		// Assert
		got := testkit.DecodeSuccess[struct {
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}](t, testkit.Request(t, fixture.router, http.MethodGet, collectionsPath+"/"+album.ID, nil, http.StatusOK))
		require.True(t, got.CreatedAt.Equal(time.Unix(0, 0)))
		require.WithinRange(t, got.UpdatedAt, before, time.Now())
	})

	invalid := map[string]map[string]any{
		"unknown type":           {"name": "Changed", "type": "general"},
		"empty type":             {"name": "Changed", "type": ""},
		"blank name":             {"name": "  ", "type": "show"},
		"long name":              {"name": strings.Repeat("a", 201), "type": "show"},
		"long description":       {"name": "Changed", "description": strings.Repeat("a", 1001)},
		"non-string description": {"name": "Changed", "description": 1},
	}
	for name, body := range invalid {
		t.Run("should reject "+name+" and keep the collection", func(t *testing.T) {
			// Arrange
			api := newCollectionRouter(t).router
			created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/"+created.ID, body, http.StatusBadRequest))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
			require.Equal(t, created, getCollection(t, api, created.ID))
		})
	}

	t.Run("should return not found when the collection does not exist", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router

		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/missing", map[string]any{"name": "New"}, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}

func TestDeleteCollection(t *testing.T) {
	t.Run("should remove only that collection", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router
		album := createCollection(t, api, map[string]any{"name": "Night Drive", "type": "album"})
		other := createCollection(t, api, map[string]any{"name": "Morning", "type": "album"})

		// Act
		testkit.Request(t, api, http.MethodDelete, collectionsPath+"/"+album.ID, nil, http.StatusNoContent)

		// Assert
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/"+album.ID, nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", missing.Code)
		require.Equal(t, []collectionData{other}, listCollections(t, api))
	})

	t.Run("should return not found when the collection does not exist", func(t *testing.T) {
		// Arrange
		api := newCollectionRouter(t).router

		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodDelete, collectionsPath+"/missing", nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}
