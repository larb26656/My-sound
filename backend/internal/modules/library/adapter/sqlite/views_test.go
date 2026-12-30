package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/repository"
	trackrepo "github.com/larb26656/My-sound/backend/internal/modules/library/track/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type viewFixture struct {
	t    *testing.T
	ctx  context.Context
	db   *database.Pool
	repo repository.TrackViews
}

func newViewFixture(t *testing.T) viewFixture {
	t.Helper()
	db := testkit.NewDatabase(t)
	return viewFixture{t: t, ctx: context.Background(), db: db, repo: NewTrackViews(db)}
}

func (f viewFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.db.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f viewFixture) track(id string, createdAt int64) {
	f.t.Helper()
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,0,'draft',?,?)`, id, id, id, createdAt, createdAt)
}

func (f viewFixture) collection(id, coverFileID string) {
	f.t.Helper()
	var cover any
	if coverFileID != "" {
		f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'covers',?,?,'[]',100,1,1)`, coverFileID, coverFileID, coverFileID)
		cover = coverFileID
	}
	f.exec(`INSERT INTO collections(id,name,description,type,cover_file_id,created_at,updated_at) VALUES(?,?,'About','album',?,1,1)`, id, "Name "+id, cover)
}

func (f viewFixture) member(collectionID, trackID string) {
	f.t.Helper()
	f.exec(`INSERT INTO collection_tracks(track_id,collection_id,position,added_at) VALUES(?,?,0,1)`, trackID, collectionID)
}

func TestGetTrackView(t *testing.T) {
	t.Run("ReturnsCollectionMembership", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		f.collection("album", "cover-1")
		f.track("song", 1)
		f.member("album", "song")
		// Act
		got, err := f.repo.GetByID(f.ctx, "song")
		// Assert
		require.NoError(t, err)
		require.Equal(t, "song", got.Track.ID())
		require.Equal(t, &repository.TrackCollection{ID: "album", Name: "Name album", Type: "album", CoverFileID: ptr("cover-1")}, got.Collection)
	})
	t.Run("ReturnsTrackWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		f.track("solo", 1)
		// Act
		got, err := f.repo.GetByID(f.ctx, "solo")
		// Assert
		require.NoError(t, err)
		require.Equal(t, "solo", got.Track.ID())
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

func TestListTrackViews(t *testing.T) {
	t.Run("KeepsStandaloneTracksAndPaginatesNewestFirst", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		f.collection("album", "")
		f.track("older", 1)
		f.track("member", 2)
		f.track("newest", 3)
		f.member("album", "member")
		// Act
		first, err := f.repo.List(f.ctx, nil, 1)
		require.NoError(t, err)
		second, err := f.repo.List(f.ctx, &trackrepo.TrackListCursor{CreatedAt: first[0].Track.CreatedAt().UnixNano(), ID: first[0].Track.ID()}, 2)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"newest"}, viewIDs(first))
		require.Nil(t, first[0].Collection)
		require.Equal(t, []string{"member", "older"}, viewIDs(second))
		require.Equal(t, "album", second[0].Collection.ID)
		require.Nil(t, second[1].Collection)
	})
	t.Run("BreaksCreationTimeTiesByTrackID", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		now := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).UnixNano()
		f.track("c", now)
		f.track("a", now)
		f.track("b", now)
		// Act
		first, err := f.repo.List(f.ctx, nil, 1)
		require.NoError(t, err)
		second, err := f.repo.List(f.ctx, &trackrepo.TrackListCursor{CreatedAt: now, ID: first[0].Track.ID()}, 2)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []string{"a"}, viewIDs(first))
		require.Equal(t, []string{"b", "c"}, viewIDs(second))
	})
}

func TestListTrackViewsByIDs(t *testing.T) {
	t.Run("ReturnsExistingTracksWithAndWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newViewFixture(t)
		f.collection("album", "cover-1")
		f.track("song", 1)
		f.track("solo", 2)
		f.member("album", "song")
		// Act
		got, err := f.repo.ListByIDs(f.ctx, []string{"solo", "missing", "song"})
		// Assert
		require.NoError(t, err)
		require.ElementsMatch(t, []string{"solo", "song"}, viewIDs(got))
		byID := map[string]repository.TrackView{}
		for _, view := range got {
			byID[view.Track.ID()] = view
		}
		require.Nil(t, byID["solo"].Collection)
		require.Equal(t, "album", byID["song"].Collection.ID)
		require.Equal(t, ptr("cover-1"), byID["song"].Collection.CoverFileID)
	})
}

func viewIDs(views []repository.TrackView) []string {
	ids := make([]string, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.Track.ID())
	}
	return ids
}

func ptr(value string) *string { return &value }
