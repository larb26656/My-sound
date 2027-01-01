package http_test

import (
	"cmp"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type collectionTrackData struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Artist          string    `json:"artist"`
	CoverURL        *string   `json:"cover_url"`
	DurationSeconds int       `json:"duration_seconds"`
	State           string    `json:"state"`
	Position        int       `json:"position"`
	AddedAt         time.Time `json:"added_at"`
}

type collectionDetailData struct {
	collectionData
	TrackIDs []string              `json:"track_ids"`
	Tracks   []collectionTrackData `json:"tracks"`
}

type collectionDetailPage struct {
	Data collectionDetailData `json:"data"`
	Meta struct {
		PageSize   int    `json:"pageSize"`
		NextCursor string `json:"nextCursor"`
	} `json:"meta"`
}

func membersPath(collectionID string) string { return collectionsPath + "/" + collectionID + "/tracks" }

func (f collectionHTTPFixture) collection(name string) collectionData {
	f.t.Helper()
	return createCollection(f.t, f.router, map[string]any{"name": name, "type": "album"})
}

func (f collectionHTTPFixture) add(collectionID, trackID string) collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionTrackData](f.t, testkit.Request(f.t, f.router, http.MethodPost, membersPath(collectionID), map[string]any{"track_id": trackID}, http.StatusCreated))
}

func (f collectionHTTPFixture) members(collectionID string) []collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionDetailData](f.t, testkit.Request(f.t, f.router, http.MethodGet, collectionsPath+"/"+collectionID+"?pageSize=100", nil, http.StatusOK)).Tracks
}

func (f collectionHTTPFixture) memberIDs(collectionID string) []string {
	f.t.Helper()
	ids := []string{}
	for _, member := range f.members(collectionID) {
		ids = append(ids, member.ID)
	}
	return ids
}

func moveBody(trackID, fromID string) map[string]any {
	return map[string]any{"track_id": trackID, "move_from_collection_id": fromID}
}

func (f collectionHTTPFixture) move(collectionID, trackID, fromID string) collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionTrackData](f.t, testkit.Request(f.t, f.router, http.MethodPost, membersPath(collectionID), moveBody(trackID, fromID), http.StatusCreated))
}

func (f collectionHTTPFixture) rejectAdd(collectionID string, body map[string]any, status int) (string, any) {
	f.t.Helper()
	failure := testkit.DecodeFailure(f.t, testkit.Request(f.t, f.router, http.MethodPost, membersPath(collectionID), body, status))
	return failure.Code, failure.Detail
}

func (f collectionHTTPFixture) remove(collectionID, trackID string) {
	f.t.Helper()
	testkit.Request(f.t, f.router, http.MethodDelete, membersPath(collectionID)+"/"+trackID, nil, http.StatusNoContent)
}

func (f collectionHTTPFixture) membersInManualOrder(collectionID string) []collectionTrackData {
	f.t.Helper()
	members := f.members(collectionID)
	slices.SortFunc(members, func(a, b collectionTrackData) int { return cmp.Compare(a.Position, b.Position) })
	return members
}

func TestAddTrackToCollection(t *testing.T) {
	t.Run("should list the added track with position and added time", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		before := time.Now()

		// Act
		added := f.add(album.ID, track)

		// Assert
		require.Equal(t, track, added.ID)
		require.Equal(t, "Opening", added.Title)
		require.Equal(t, "Artist", added.Artist)
		require.Equal(t, 120, added.DurationSeconds)
		require.Equal(t, "ready", added.State)
		require.Equal(t, 0, added.Position)
		require.WithinRange(t, added.AddedAt, before, time.Now())
		require.Equal(t, []collectionTrackData{added}, f.members(album.ID))
	})

	t.Run("should append to the end of the manual order", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		first, second, third := f.track("C"), f.track("A"), f.track("B")
		f.add(album.ID, first)
		f.add(album.ID, second)
		f.exec(`UPDATE collection_tracks SET position = 5 WHERE track_id = ?`, first)

		// Act
		added := f.add(album.ID, third)

		// Assert
		require.Equal(t, 6, added.Position)
		require.Equal(t, []string{second, first, third}, f.memberIDs(album.ID))
	})

	t.Run("should reject a draft track", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		draft := f.draftTrack("Draft")

		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{"track_id": draft}, http.StatusConflict)

		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Empty(t, f.members(album.ID))
	})

	t.Run("should reject a duplicate membership", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		added := f.add(album.ID, track)

		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{"track_id": track}, http.StatusConflict)

		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Equal(t, []collectionTrackData{added}, f.members(album.ID))
	})

	t.Run("should return not found for an unknown track or collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track := f.collection("Night Drive"), f.track("Opening")

		// Act
		unknownTrack, _ := f.rejectAdd(album.ID, map[string]any{"track_id": "missing"}, http.StatusNotFound)
		unknownCollection, _ := f.rejectAdd("missing", map[string]any{"track_id": track}, http.StatusNotFound)

		// Assert
		require.Equal(t, "NOT_FOUND", unknownTrack)
		require.Equal(t, "NOT_FOUND", unknownCollection)
	})

	t.Run("should reject a missing track ID", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")

		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{}, http.StatusBadRequest)

		// Assert
		require.Equal(t, "VALIDATION", code)
	})
}

func TestMoveTrackToCollection(t *testing.T) {
	t.Run("should reject an implicit move and name the current collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		f.add(from.ID, track)

		// Act
		code, detail := f.rejectAdd(to.ID, map[string]any{"track_id": track}, http.StatusConflict)

		// Assert
		require.Equal(t, "TRACK_IN_ANOTHER_COLLECTION", code)
		require.Equal(t, map[string]any{"collection": map[string]any{"id": from.ID, "name": "Night Drive", "type": "album"}}, detail)
		require.Equal(t, []string{track}, f.memberIDs(from.ID))
		require.Empty(t, f.members(to.ID))
	})

	t.Run("should move to the end with a new added time", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		from, to, track, resident := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening"), f.track("Resident")
		f.add(from.ID, track)
		f.add(to.ID, resident)
		f.exec(`UPDATE collection_tracks SET added_at = 1 WHERE track_id = ?`, track)
		before := time.Now()

		// Act
		moved := f.move(to.ID, track, from.ID)

		// Assert
		require.Equal(t, 1, moved.Position)
		require.WithinRange(t, moved.AddedAt, before, time.Now())
		require.Empty(t, f.members(from.ID))
		require.Equal(t, []string{resident, track}, f.memberIDs(to.ID))
	})

	t.Run("should reject a move from a stale collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		stale, current, to, track := f.collection("Stale"), f.collection("Current"), f.collection("Target"), f.track("Opening")
		f.add(current.ID, track)

		// Act
		code, detail := f.rejectAdd(to.ID, moveBody(track, stale.ID), http.StatusConflict)

		// Assert
		require.Equal(t, "TRACK_IN_ANOTHER_COLLECTION", code)
		require.Equal(t, map[string]any{"collection": map[string]any{"id": current.ID, "name": "Current", "type": "album"}}, detail)
		require.Equal(t, []string{track}, f.memberIDs(current.ID))
	})

	t.Run("should reject a move of a track without a collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")

		// Act
		code, _ := f.rejectAdd(to.ID, moveBody(track, from.ID), http.StatusConflict)

		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Empty(t, f.members(to.ID))
	})

	t.Run("should keep the previous membership when the move fails", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		added := f.add(from.ID, track)
		f.exec(`CREATE TRIGGER reject_move BEFORE INSERT ON collection_tracks BEGIN SELECT RAISE(ABORT, 'move failed'); END`)

		// Act
		testkit.Request(t, f.router, http.MethodPost, membersPath(to.ID), moveBody(track, from.ID), http.StatusInternalServerError)

		// Assert
		require.Equal(t, []collectionTrackData{added}, f.members(from.ID))
		require.Empty(t, f.members(to.ID))
	})
}

func TestRemoveTrackFromCollection(t *testing.T) {
	t.Run("should remove the membership and keep the track", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)

		// Act
		f.remove(album.ID, track)

		// Assert
		members := f.members(album.ID)
		require.NotNil(t, members)
		require.Empty(t, members)
		var remaining int
		require.NoError(t, f.pool.QueryRow(`SELECT COUNT(*) FROM tracks WHERE id = ?`, track).Scan(&remaining))
		require.Equal(t, 1, remaining)
	})

	t.Run("should record a new added time at the end when readding", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track, other := f.collection("Night Drive"), f.track("Opening"), f.track("Closing")
		f.add(album.ID, track)
		f.add(album.ID, other)
		f.exec(`UPDATE collection_tracks SET added_at = 1 WHERE track_id = ?`, track)
		f.remove(album.ID, track)
		before := time.Now()

		// Act
		readded := f.add(album.ID, track)

		// Assert
		require.WithinRange(t, readded.AddedAt, before, time.Now())
		require.Equal(t, []string{other, track}, f.memberIDs(album.ID))
	})

	t.Run("should return not found when the track is in another collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, other, track := f.collection("Night Drive"), f.collection("Other"), f.track("Opening")
		f.add(album.ID, track)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.router, http.MethodDelete, membersPath(other.ID)+"/"+track, nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
		require.Equal(t, []string{track}, f.memberIDs(album.ID))
	})

	t.Run("should drop the membership when the track is deleted", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)

		// Act
		f.exec(`DELETE FROM tracks WHERE id = ?`, track)

		// Assert
		require.Empty(t, f.members(album.ID))
	})
}

func TestEditCollectionKeepsMembership(t *testing.T) {
	for _, change := range [][2]string{{"album", "show"}, {"show", "album"}} {
		t.Run("should keep membership order and added times from "+change[0]+" to "+change[1], func(t *testing.T) {
			// Arrange
			f := newCollectionRouter(t)
			collection := createCollection(t, f.router, map[string]any{"name": "Mix", "type": change[0]})
			first, second, third := f.track("C"), f.track("A"), f.track("B")
			f.add(collection.ID, first)
			f.add(collection.ID, second)
			f.add(collection.ID, third)
			f.exec(`UPDATE collection_tracks SET position = 7, added_at = 2000000000 WHERE track_id = ?`, first)
			f.exec(`UPDATE collection_tracks SET added_at = 3000000000 WHERE track_id = ?`, second)
			f.exec(`UPDATE collection_tracks SET added_at = 1000000000 WHERE track_id = ?`, third)
			before := f.membersInManualOrder(collection.ID)
			require.Len(t, before, 3)

			// Act
			editCollection(t, f.router, collection.ID, map[string]any{"type": change[1]})

			// Assert
			require.Equal(t, before, f.membersInManualOrder(collection.ID))
		})
	}
}

func TestDeleteCollectionDetachesTracks(t *testing.T) {
	t.Run("should detach and keep tracks", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album, other := f.collection("Night Drive"), f.collection("Morning")
		first, second, elsewhere := f.track("Opening"), f.track("Closing"), f.track("Elsewhere")
		f.add(album.ID, first)
		f.add(album.ID, second)
		kept := f.add(other.ID, elsewhere)

		// Act
		testkit.Request(t, f.router, http.MethodDelete, collectionsPath+"/"+album.ID, nil, http.StatusNoContent)

		// Assert
		var remaining int
		require.NoError(t, f.pool.QueryRow(`SELECT COUNT(*) FROM tracks WHERE id IN (?, ?)`, first, second).Scan(&remaining))
		require.Equal(t, 2, remaining)
		require.Equal(t, []collectionTrackData{kept}, f.members(other.ID))
		f.add(other.ID, first)
	})
}

func TestGetCollectionTrackPages(t *testing.T) {
	t.Run("should return the next track page when a cursor is supplied", func(t *testing.T) {
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		first, second := f.track("Opening"), f.track("Closing")
		f.add(album.ID, first)
		f.add(album.ID, second)

		one := testkit.Decode[collectionDetailPage](t, testkit.Request(t, f.router, http.MethodGet, collectionsPath+"/"+album.ID+"?pageSize=1", nil, http.StatusOK))
		two := testkit.Decode[collectionDetailPage](t, testkit.Request(t, f.router, http.MethodGet, collectionsPath+"/"+album.ID+"?pageSize=1&cursor="+one.Meta.NextCursor, nil, http.StatusOK))

		require.Equal(t, []string{first}, []string{one.Data.Tracks[0].ID})
		require.Equal(t, []string{first, second}, one.Data.TrackIDs)
		require.NotEmpty(t, one.Meta.NextCursor)
		require.Equal(t, []string{second}, []string{two.Data.Tracks[0].ID})
		require.Equal(t, []string{first, second}, two.Data.TrackIDs)
		require.Empty(t, two.Meta.NextCursor)
	})
}
