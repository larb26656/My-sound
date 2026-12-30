package bootstrap_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/bootstrap"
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
	Tracks []collectionTrackData `json:"tracks"`
}

// membershipFixture is an assembled app with helpers for Collection membership.
type membershipFixture struct {
	t   *testing.T
	app *bootstrap.App
	api http.Handler
}

func newMembershipFixture(t *testing.T) membershipFixture {
	t.Helper()
	app, api := newCollectionAPI(t)
	return membershipFixture{t: t, app: app, api: api}
}

func (f membershipFixture) collection(name string) collectionData {
	f.t.Helper()
	return createCollection(f.t, f.api, map[string]any{"name": name, "type": "album"})
}

func (f membershipFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	_, err := f.app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(f.t, err)
	_, err = f.app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	require.NoError(f.t, err)
	return id
}

func membersPath(collectionID string) string { return collectionsPath + "/" + collectionID + "/tracks" }

func (f membershipFixture) add(collectionID, trackID string) collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionTrackData](f.t, testkit.Request(f.t, f.api, http.MethodPost, membersPath(collectionID), map[string]any{"track_id": trackID}, http.StatusCreated))
}

func (f membershipFixture) members(collectionID string) []collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionDetailData](f.t, testkit.Request(f.t, f.api, http.MethodGet, collectionsPath+"/"+collectionID, nil, http.StatusOK)).Tracks
}

func (f membershipFixture) memberIDs(collectionID string) []string {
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

func (f membershipFixture) move(collectionID, trackID, fromID string) collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionTrackData](f.t, testkit.Request(f.t, f.api, http.MethodPost, membersPath(collectionID), moveBody(trackID, fromID), http.StatusCreated))
}

func (f membershipFixture) rejectAdd(collectionID string, body map[string]any, status int) (string, any) {
	f.t.Helper()
	failure := testkit.DecodeFailure(f.t, testkit.Request(f.t, f.api, http.MethodPost, membersPath(collectionID), body, status))
	return failure.Code, failure.Detail
}

func (f membershipFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.app.Pool.Exec(query, args...)
	require.NoError(f.t, err)
}

func TestAddTrackToCollection(t *testing.T) {
	t.Run("ListsAddedTrackWithPositionAndAddedTime", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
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
	t.Run("AppendsToEndOfManualOrder", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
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
	t.Run("RejectsDraftTrack", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		draft := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Draft", "artist": "Artist"}, http.StatusCreated))
		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{"track_id": draft.ID}, http.StatusConflict)
		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Empty(t, f.members(album.ID))
	})
	t.Run("RejectsDuplicate", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		added := f.add(album.ID, track)
		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{"track_id": track}, http.StatusConflict)
		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Equal(t, []collectionTrackData{added}, f.members(album.ID))
	})
	t.Run("ReturnsNotFoundForUnknownTrackOrCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		// Act
		unknownTrack, _ := f.rejectAdd(album.ID, map[string]any{"track_id": "missing"}, http.StatusNotFound)
		unknownCollection, _ := f.rejectAdd("missing", map[string]any{"track_id": track}, http.StatusNotFound)
		// Assert
		require.Equal(t, "NOT_FOUND", unknownTrack)
		require.Equal(t, "NOT_FOUND", unknownCollection)
	})
	t.Run("RejectsMissingTrackID", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		// Act
		code, _ := f.rejectAdd(album.ID, map[string]any{}, http.StatusBadRequest)
		// Assert
		require.Equal(t, "VALIDATION", code)
	})
	t.Run("StorageRejectsSecondMembership", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, other, track := f.collection("Night Drive"), f.collection("Other"), f.track("Opening")
		f.add(album.ID, track)
		// Act
		_, err := f.app.Pool.Exec(`INSERT INTO collection_tracks (track_id, collection_id, position, added_at) VALUES (?, ?, 0, 1)`, track, other.ID)
		// Assert
		require.ErrorContains(t, err, "UNIQUE constraint failed")
	})
}

func TestMoveTrackToCollection(t *testing.T) {
	t.Run("RejectsImplicitMoveAndNamesCurrentCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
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
	t.Run("MovesToEndWithNewAddedTime", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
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
	t.Run("RejectsMoveFromStaleCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		stale, current, to, track := f.collection("Stale"), f.collection("Current"), f.collection("Target"), f.track("Opening")
		f.add(current.ID, track)
		// Act
		code, detail := f.rejectAdd(to.ID, moveBody(track, stale.ID), http.StatusConflict)
		// Assert
		require.Equal(t, "TRACK_IN_ANOTHER_COLLECTION", code)
		require.Equal(t, map[string]any{"collection": map[string]any{"id": current.ID, "name": "Current", "type": "album"}}, detail)
		require.Equal(t, []string{track}, f.memberIDs(current.ID))
	})
	t.Run("RejectsMoveOfTrackWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		// Act
		code, _ := f.rejectAdd(to.ID, moveBody(track, from.ID), http.StatusConflict)
		// Assert
		require.Equal(t, "CONFLICT", code)
		require.Empty(t, f.members(to.ID))
	})
	t.Run("KeepsPreviousMembershipWhenMoveFails", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		added := f.add(from.ID, track)
		f.exec(`CREATE TRIGGER reject_move BEFORE INSERT ON collection_tracks BEGIN SELECT RAISE(ABORT, 'move failed'); END`)
		// Act
		testkit.Request(t, f.api, http.MethodPost, membersPath(to.ID), moveBody(track, from.ID), http.StatusInternalServerError)
		// Assert
		require.Equal(t, []collectionTrackData{added}, f.members(from.ID))
		require.Empty(t, f.members(to.ID))
	})
}

func (f membershipFixture) remove(collectionID, trackID string) {
	f.t.Helper()
	testkit.Request(f.t, f.api, http.MethodDelete, membersPath(collectionID)+"/"+trackID, nil, http.StatusNoContent)
}

func TestRemoveTrackFromCollection(t *testing.T) {
	t.Run("RemovesMembershipAndKeepsTrack", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)
		// Act
		f.remove(album.ID, track)
		// Assert
		members := f.members(album.ID)
		require.NotNil(t, members)
		require.Empty(t, members)
		testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks/"+track, nil, http.StatusOK)
	})
	t.Run("ReaddingRecordsNewAddedTimeAtEnd", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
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
	t.Run("ReturnsNotFoundWhenTrackIsElsewhere", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, other, track := f.collection("Night Drive"), f.collection("Other"), f.track("Opening")
		f.add(album.ID, track)
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodDelete, membersPath(other.ID)+"/"+track, nil, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
		require.Equal(t, []string{track}, f.memberIDs(album.ID))
	})
	t.Run("DeletingTrackRemovesItsMembership", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)
		// Act
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/tracks/"+track, nil, http.StatusNoContent)
		// Assert
		require.Empty(t, f.members(album.ID))
	})
}

func TestCollectionMembershipAndPlaylists(t *testing.T) {
	t.Run("MembershipChangesKeepPlaylistMembership", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		playlist := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
		path := "/api/v1/playlists/" + playlist.ID
		testkit.Request(t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": track}, http.StatusCreated)
		inPlaylist := func() {
			t.Helper()
			detail := testkit.DecodeSuccess[struct {
				Tracks []trackMembershipData `json:"tracks"`
			}](t, testkit.Request(t, f.api, http.MethodGet, path, nil, http.StatusOK))
			require.Len(t, detail.Tracks, 1)
			require.Equal(t, track, detail.Tracks[0].ID)
		}
		// Act & Assert
		f.add(from.ID, track)
		inPlaylist()
		f.move(to.ID, track, from.ID)
		inPlaylist()
		f.remove(to.ID, track)
		inPlaylist()
	})
}

type trackCollectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type trackMembershipData struct {
	ID         string               `json:"id"`
	Collection *trackCollectionData `json:"collection"`
}

func TestTrackCollection(t *testing.T) {
	t.Run("IsNullForTrackWithoutCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		// Act
		created := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Solo", "artist": "Artist"}, http.StatusCreated))
		// Assert
		require.Contains(t, created, "collection")
		require.Nil(t, created["collection"])
	})
	t.Run("ReportsCurrentCollectionInResponses", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track, solo := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening"), f.track("Solo")
		f.add(from.ID, track)
		f.move(to.ID, track, from.ID)
		want := &trackCollectionData{ID: to.ID, Name: "Morning", Type: "album"}
		path := "/api/v1/tracks/" + track
		// Act
		got := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodGet, path, nil, http.StatusOK))
		edited := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodPut, path+"/metadata", map[string]any{"title": "New", "artist": "Artist"}, http.StatusOK))
		listed := testkit.DecodeSuccess[[]trackMembershipData](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
		// Assert
		require.Equal(t, want, got.Collection)
		require.Equal(t, want, edited.Collection)
		require.ElementsMatch(t, []trackMembershipData{{ID: track, Collection: want}, {ID: solo}}, listed)
	})
	t.Run("IsNullAfterRemoval", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)
		f.remove(album.ID, track)
		// Act
		got := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks/"+track, nil, http.StatusOK))
		// Assert
		require.Contains(t, got, "collection")
		require.Nil(t, got["collection"])
	})
}
