package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	collectiondomain "github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	trackdomain "github.com/larb26656/My-sound/backend/internal/modules/library/track/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type viewFixture struct {
	t           *testing.T
	ctx         context.Context
	db          *database.Pool
	repo        repository.TrackViews
	tracks      *tracksqlite.Repository
	collections *collectionsqlite.Repository
}

func newViewFixture(t *testing.T) viewFixture {
	t.Helper()
	db := testkit.NewDatabase(t)
	return viewFixture{
		t:           t,
		ctx:         context.Background(),
		db:          db,
		repo:        NewTrackViews(db),
		tracks:      tracksqlite.NewRepository(db),
		collections: collectionsqlite.NewRepository(db),
	}
}

func (f viewFixture) track(title string, createdAt time.Time) *trackdomain.Track {
	f.t.Helper()
	track := &trackdomain.Track{ID: uuid.NewString(), Title: title, Artist: "Artist", AudioKey: title, State: trackdomain.Draft, CreatedAt: createdAt, UpdatedAt: createdAt}
	require.NoError(f.t, f.tracks.Create(f.ctx, track))
	return track
}

func (f viewFixture) trackWithID(id, title string, createdAt time.Time) *trackdomain.Track {
	f.t.Helper()
	track := &trackdomain.Track{
		ID: id, Title: title, Artist: "Artist", AudioKey: title, DurationSeconds: 0,
		State: trackdomain.Draft, CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	require.NoError(f.t, f.tracks.Create(f.ctx, track))
	return track
}

func (f viewFixture) collection(name, coverFileID string) *collectiondomain.Collection {
	f.t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	collection, err := collectiondomain.NewCollection(collectiondomain.Details{Name: name, Type: collectiondomain.Album}, now)
	require.NoError(f.t, err)
	require.NoError(f.t, f.collections.Create(f.ctx, collection))
	if coverFileID != "" {
		_, err := f.db.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'covers',?,?,'[]',100,1,1)`, coverFileID, coverFileID, coverFileID)
		require.NoError(f.t, err)
		collection.SetCover(&coverFileID, now)
		require.NoError(f.t, f.collections.UpdateCover(f.ctx, collection))
	}
	return collection
}

func (f viewFixture) member(collection *collectiondomain.Collection, track *trackdomain.Track) {
	f.t.Helper()
	membership, err := collectiondomain.RestoreMembership(collectiondomain.StoredMembership{
		TrackID: track.ID, CollectionID: collection.ID(), Position: 0, AddedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	})
	require.NoError(f.t, err)
	require.NoError(f.t, f.collections.AddMembership(f.ctx, membership))
}

func TestGetByID(t *testing.T) {
	t.Run("ReturnsCollectionMembership", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		album := f.collection("Night Drive", "cover-1")
		song := f.track("song", time.Unix(0, 1).UTC())
		f.member(album, song)
		// Act
		got, err := f.repo.GetByID(f.ctx, song.ID)
		// Assert
		require.NoError(t, err)
		require.Equal(t, song.ID, got.Track.ID)
		require.Equal(t, &repository.TrackCollection{ID: album.ID(), Name: "Night Drive", Type: "album", CoverFileID: ptr("cover-1")}, got.Collection)
	})
	t.Run("ReturnsTrackWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		solo := f.track("solo", time.Unix(0, 1).UTC())
		// Act
		got, err := f.repo.GetByID(f.ctx, solo.ID)
		// Assert
		require.NoError(t, err)
		require.Equal(t, solo.ID, got.Track.ID)
		require.Nil(t, got.Collection)
	})
	t.Run("ReturnsNotFoundWhenTrackDoesNotExist", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		// Act
		_, err := f.repo.GetByID(f.ctx, "missing")
		// Assert
		var failure *apperr.AppError
		require.ErrorAs(t, err, &failure)
		require.Equal(t, apperr.ResourceNotFound.Code, failure.Code)
	})
}

func TestList(t *testing.T) {
	t.Run("KeepsStandaloneTracksAndPaginatesNewestFirst", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		album := f.collection("Night Drive", "")
		older := f.track("older", time.Unix(0, 1).UTC())
		member := f.track("member", time.Unix(0, 2).UTC())
		newest := f.track("newest", time.Unix(0, 3).UTC())
		f.member(album, member)
		// Act
		first, err := f.repo.List(f.ctx, nil, 1)
		require.NoError(t, err)
		second, err := f.repo.List(f.ctx, &repository.TrackViewListCursor{CreatedAt: first[0].Track.CreatedAt.UnixNano(), ID: first[0].Track.ID}, 2)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{newest.ID}, viewIDs(first))
		require.Nil(t, first[0].Collection)
		require.Equal(t, []string{member.ID, older.ID}, viewIDs(second))
		require.Equal(t, album.ID(), second[0].Collection.ID)
		require.Nil(t, second[1].Collection)
	})
	t.Run("BreaksCreationTimeTiesByTrackID", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		f.trackWithID("c", "c", now)
		f.trackWithID("a", "a", now)
		f.trackWithID("b", "b", now)
		// Act
		first, err := f.repo.List(f.ctx, nil, 1)
		require.NoError(t, err)
		second, err := f.repo.List(f.ctx, &repository.TrackViewListCursor{CreatedAt: now.UnixNano(), ID: first[0].Track.ID}, 2)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, viewIDs(first))
		require.Equal(t, []string{"b", "c"}, viewIDs(second))
	})
}

func TestListByIDs(t *testing.T) {
	t.Run("ReturnsExistingTracksWithAndWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		album := f.collection("Night Drive", "cover-1")
		song := f.track("song", time.Unix(0, 1).UTC())
		solo := f.track("solo", time.Unix(0, 2).UTC())
		f.member(album, song)
		// Act
		got, err := f.repo.ListByIDs(f.ctx, []string{solo.ID, "missing", song.ID})
		// Assert
		require.NoError(t, err)
		require.ElementsMatch(t, []string{solo.ID, song.ID}, viewIDs(got))
		byID := map[string]repository.TrackView{}
		for _, view := range got {
			byID[view.Track.ID] = view
		}
		require.Nil(t, byID[solo.ID].Collection)
		require.Equal(t, album.ID(), byID[song.ID].Collection.ID)
		require.Equal(t, ptr("cover-1"), byID[song.ID].Collection.CoverFileID)
	})
}

func viewIDs(views []repository.TrackView) []string {
	ids := make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.Track.ID)
	}
	return ids
}

func ptr(value string) *string { return &value }
