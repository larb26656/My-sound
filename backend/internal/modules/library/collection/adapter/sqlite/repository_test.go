package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

var createdAt = time.Date(2026, 12, 29, 12, 0, 0, 123, time.UTC)

type fixture struct {
	t    *testing.T
	ctx  context.Context
	db   *database.Pool
	repo *Repository
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	db := testkit.NewDatabase(t)
	return fixture{t: t, ctx: context.Background(), db: db, repo: NewRepository(db)}
}

func ptr(value string) *string { return &value }

func requireCode(t *testing.T, err error, want apperr.Definition) {
	t.Helper()
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, want.Code, failure.Code)
}

func (f fixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.db.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f fixture) collection(id string, at time.Time) *model.Collection {
	f.t.Helper()
	collection := &model.Collection{ID: id, Name: "Name " + id, Description: ptr("About"), Type: model.Album, CreatedAt: at, UpdatedAt: at}
	require.NoError(f.t, f.repo.Create(f.ctx, collection))
	return collection
}

func (f fixture) file(id string) *string {
	f.t.Helper()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'covers',?,?,'[]',100,1,1)`, id, id, id)
	return &id
}

func (f fixture) get(id string) *model.Collection {
	f.t.Helper()
	collection, err := f.repo.GetByID(f.ctx, id)
	require.NoError(f.t, err)
	return collection
}

func TestGetByID(t *testing.T) {
	t.Run("ReturnsCreatedCollection", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		want := &model.Collection{ID: "id", Name: "Talk", Description: ptr("Weekly"), Type: model.Show, CoverFileID: f.file("cover"), CreatedAt: createdAt, UpdatedAt: createdAt}
		require.NoError(t, f.repo.Create(f.ctx, want))
		// Act
		got, err := f.repo.GetByID(f.ctx, want.ID)
		// Assert
		require.NoError(t, err)
		require.Equal(t, want, got)
	})
	t.Run("ReturnsNotFoundWhenMissing", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		// Act
		_, err := f.repo.GetByID(f.ctx, "missing")
		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestCreate(t *testing.T) {
	t.Run("StorageRejectsUnknownType", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		// Act
		_, err := f.db.Exec(`INSERT INTO collections (id, name, type, created_at, updated_at) VALUES ('id', 'Mix', 'general', 1, 1)`)
		// Assert
		require.ErrorContains(t, err, "CHECK constraint failed")
	})
}

func TestList(t *testing.T) {
	t.Run("ReturnsNewestFirstThenIDAscending", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		oldest := f.collection("a", createdAt)
		second := f.collection("c", createdAt.Add(time.Hour))
		first := f.collection("b", createdAt.Add(time.Hour))
		// Act
		got, err := f.repo.ListAll(f.ctx)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []*model.Collection{first, second, oldest}, got)
	})

	t.Run("ContinuesAfterTheCursorPosition", func(t *testing.T) {
		f := newFixture(t)
		first := f.collection("a", createdAt)
		second := f.collection("b", createdAt)
		third := f.collection("c", createdAt)

		page, err := f.repo.List(f.ctx, nil, 1)
		require.NoError(t, err)
		rest, err := f.repo.List(f.ctx, &repository.CollectionListCursor{CreatedAt: createdAt.UnixNano(), ID: page[0].ID}, 2)

		require.NoError(t, err)
		require.Equal(t, []*model.Collection{first}, page)
		require.Equal(t, []*model.Collection{second, third}, rest)
	})
}

func TestUpdateDetails(t *testing.T) {
	t.Run("StoresDetailsAndKeepsCover", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		collection := f.collection("a", createdAt)
		stale := f.get("a")
		cover := f.file("cover")
		collection.CoverFileID = cover
		require.NoError(t, f.repo.UpdateCover(f.ctx, collection))
		stale.Name, stale.Description, stale.Type, stale.UpdatedAt = "Talk", nil, model.Show, createdAt.Add(time.Hour)
		// Act
		err := f.repo.UpdateDetails(f.ctx, stale)
		// Assert
		require.NoError(t, err)
		got := f.get("a")
		require.Equal(t, "Talk", got.Name)
		require.Equal(t, model.Show, got.Type)
		require.Equal(t, cover, got.CoverFileID)
		require.Equal(t, createdAt.Add(time.Hour), got.UpdatedAt)
	})
	t.Run("ReturnsNotFoundWhenMissing", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		collection := f.collection("a", createdAt)
		require.NoError(t, f.repo.Delete(f.ctx, "a"))
		// Act
		err := f.repo.UpdateDetails(f.ctx, collection)
		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestUpdateCover(t *testing.T) {
	t.Run("StoresAndClearsCover", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		collection := f.collection("a", createdAt)
		for _, cover := range []*string{f.file("cover"), nil} {
			collection.CoverFileID, collection.UpdatedAt = cover, createdAt.Add(time.Hour)
			// Act
			err := f.repo.UpdateCover(f.ctx, collection)
			// Assert
			require.NoError(t, err)
			require.Equal(t, collection, f.get("a"))
		}
	})
	t.Run("RejectsUnknownFile", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		collection := f.collection("a", createdAt)
		collection.CoverFileID = ptr("missing")
		// Act
		err := f.repo.UpdateCover(f.ctx, collection)
		// Assert
		require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
	})
}

func TestDelete(t *testing.T) {
	t.Run("RemovesMembershipsAndKeepsTracks", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		f.member("a", "t1", 0)
		// Act
		err := f.repo.Delete(f.ctx, "a")
		// Assert
		require.NoError(t, err)
		_, err = f.repo.GetByID(f.ctx, "a")
		requireCode(t, err, apperr.ResourceNotFound)
		require.Empty(t, f.members("a"))
		var tracks int
		require.NoError(t, f.db.QueryRow(`SELECT COUNT(*) FROM tracks WHERE id = 't1'`).Scan(&tracks))
		require.Equal(t, 1, tracks)
	})
	t.Run("ReturnsNotFoundWhenMissing", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		// Act
		err := f.repo.Delete(f.ctx, "missing")
		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
	})
}

func TestRejectsInvalidPersistedCollection(t *testing.T) {
	f := newFixture(t)
	f.exec(`PRAGMA ignore_check_constraints = ON`)
	f.exec(`INSERT INTO collections(id,name,type,created_at,updated_at) VALUES ('bad','Name','invalid',1,1)`)
	_, err := f.repo.GetByID(f.ctx, "bad")
	require.ErrorContains(t, err, "invalid collection type")
	f.exec(`INSERT INTO collections(id,name,type,created_at,updated_at) VALUES ('  ','Name','album',1,1)`)
	_, err = f.repo.GetByID(f.ctx, "  ")
	require.ErrorContains(t, err, "invalid collection ID")
}
