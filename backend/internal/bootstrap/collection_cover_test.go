package bootstrap_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const nonSquareWebP = "UklGRhwAAABXRUJQVlA4TBAAAAAvA0AAAAdQv6hf/wMR0f8A"

func collectionPath(id string) string { return collectionsPath + "/" + id }

// issuedCoverURL returns the cover URL currently issued for the owner at ownerPath.
func (f membershipFixture) issuedCoverURL(ownerPath string) *string {
	f.t.Helper()
	return f.owner(ownerPath).CoverURL
}

// media sends an unauthenticated request to the media endpoint.
func (f membershipFixture) media(method, url string, body []byte) int {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w.Code
}

// uploadCover stores a pending cover upload for the owner at ownerPath.
func (f membershipFixture) uploadCover(ownerPath, encoded string) string {
	f.t.Helper()
	content, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(f.t, err)
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, ownerPath+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
	require.Equal(f.t, http.StatusCreated, f.media(http.MethodPut, upload.UploadURL, content))
	return upload.FileID
}

func confirmPath(ownerPath, fileID string) string {
	return ownerPath + "/cover/uploads/" + fileID + "/confirm"
}

// setCover uploads and attaches a cover, returning its URL.
func (f membershipFixture) setCover(ownerPath string) *string {
	f.t.Helper()
	fileID := f.uploadCover(ownerPath, coverWebP)
	testkit.Request(f.t, f.api, http.MethodPost, confirmPath(ownerPath, fileID), nil, http.StatusOK)
	return f.issuedCoverURL(ownerPath)
}

func (f membershipFixture) removeCover(ownerPath string) {
	f.t.Helper()
	testkit.Request(f.t, f.api, http.MethodDelete, ownerPath+"/cover", nil, http.StatusNoContent)
}

func (f membershipFixture) requireServed(url *string) {
	f.t.Helper()
	require.Equal(f.t, http.StatusOK, f.media(http.MethodGet, *url, nil))
}

func TestCollectionCover(t *testing.T) {
	t.Run("IsNullForNewCollection", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		created := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, api, http.MethodPost, collectionsPath, map[string]any{"name": "Night Drive", "type": "album"}, http.StatusCreated))
		// Assert
		require.Contains(t, created, "cover_url")
		require.Nil(t, created["cover_url"])
	})
	t.Run("ReportsConfirmedCoverInResponses", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		want := f.collection("Night Drive")
		fileID := f.uploadCover(collectionPath(want.ID), coverWebP)
		// Act
		confirmed := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(want.ID), fileID), nil, http.StatusOK))
		want.CoverURL = confirmed.CoverURL
		// Assert
		require.NotNil(t, want.CoverURL)
		require.Equal(t, want, confirmed)
		require.Equal(t, want, getCollection(t, f.api, want.ID))
		require.Equal(t, []collectionData{want}, listCollections(t, f.api))
		f.requireServed(want.CoverURL)
	})
	t.Run("KeepsCoverWhenConfirmedAgainOrEdited", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		fileID := f.uploadCover(collectionPath(album.ID), coverWebP)
		confirmed := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), fileID), nil, http.StatusOK))
		cover := confirmed.CoverURL
		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), fileID), nil, http.StatusOK)
		edited := editCollection(t, f.api, album.ID, map[string]any{"name": "Morning"})
		// Assert
		require.Equal(t, cover, edited.CoverURL)
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		f.requireServed(edited.CoverURL)
	})
	t.Run("ReplacesAndRemovesCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		f.setCover(collectionPath(album.ID))
		// Act & Assert
		replacement := f.setCover(collectionPath(album.ID))
		require.Equal(t, replacement, getCollection(t, f.api, album.ID).CoverURL)
		f.removeCover(collectionPath(album.ID))
		require.Nil(t, getCollection(t, f.api, album.ID).CoverURL)
	})
	t.Run("RejectsNonSquareImageAndKeepsCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		cover := f.setCover(collectionPath(album.ID))
		invalid := f.uploadCover(collectionPath(album.ID), nonSquareWebP)
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), invalid), nil, http.StatusBadRequest))
		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		var state string
		require.NoError(t, f.app.Pool.QueryRow(`SELECT state FROM files WHERE id = ?`, invalid).Scan(&state))
		require.Equal(t, "rejected", state)
	})
	t.Run("ReturnsConflictWhenFileIsNotUploaded", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		path := collectionPath(f.collection("Night Drive").ID)
		upload := testkit.DecodeSuccess[struct {
			FileID string `json:"file_id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, path+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(path, upload.FileID), nil, http.StatusConflict))
		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})
	t.Run("RejectsFileIssuedForAnotherOwner", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, other, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		for _, owner := range []string{collectionPath(other.ID), "/api/v1/tracks/" + track} {
			foreign := f.uploadCover(owner, coverWebP)
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), foreign), nil, http.StatusBadRequest))
			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		}
		require.Nil(t, getCollection(t, f.api, album.ID).CoverURL)
	})
	t.Run("KeepsCollectionAndCoverWhenDeletionFails", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)
		cover := f.setCover(collectionPath(album.ID))
		f.exec(`CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
		// Act
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(album.ID), nil, http.StatusInternalServerError)
		// Assert
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		require.Equal(t, []string{track}, f.memberIDs(album.ID))
		f.requireServed(cover)
	})
	t.Run("ReturnsNotFoundWhenCollectionDoesNotExist", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		missing := collectionPath("missing")
		// Act & Assert
		testkit.Request(t, api, http.MethodPost, missing+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusNotFound)
		testkit.Request(t, api, http.MethodPost, confirmPath(missing, "file"), nil, http.StatusNotFound)
		testkit.Request(t, api, http.MethodDelete, missing+"/cover", nil, http.StatusNotFound)
	})
}

type trackCoverData struct {
	ID              string  `json:"id"`
	CoverURL        *string `json:"cover_url"`
	DisplayCoverURL *string `json:"display_cover_url"`
}

type ownerCoverData struct {
	CoverURL *string          `json:"cover_url"`
	Tracks   []trackCoverData `json:"tracks"`
}

func trackPath(id string) string { return "/api/v1/tracks/" + id }

// playlist creates a Playlist holding trackID and returns its path.
func (f membershipFixture) playlist(trackID string) string {
	f.t.Helper()
	created := testkit.DecodeSuccess[trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
	path := "/api/v1/playlists/" + created.ID
	testkit.Request(f.t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
	return path
}

func (f membershipFixture) owner(path string) ownerCoverData {
	f.t.Helper()
	return testkit.DecodeSuccess[ownerCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, path, nil, http.StatusOK))
}

func findCover(t *testing.T, tracks []trackCoverData, id string) trackCoverData {
	t.Helper()
	for _, track := range tracks {
		if track.ID == id {
			return track
		}
	}
	require.FailNow(t, "track is missing", id)
	return trackCoverData{}
}

// requireCovers checks every representation of a Track. collectionID is
// empty when the Track has no Collection.
func (f membershipFixture) requireCovers(want trackCoverData, playlist, collectionID string) {
	f.t.Helper()
	got := testkit.DecodeSuccess[trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, trackPath(want.ID), nil, http.StatusOK))
	require.Equal(f.t, want, got, "track")
	listed := testkit.DecodeSuccess[[]trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
	require.Equal(f.t, want, findCover(f.t, listed, want.ID), "track list")
	require.Equal(f.t, want, findCover(f.t, f.owner(playlist).Tracks, want.ID), "playlist track")
	if collectionID != "" {
		require.Equal(f.t, want, findCover(f.t, f.owner(collectionPath(collectionID)).Tracks, want.ID), "collection track")
	}
}

func TestTrackDisplayCover(t *testing.T) {
	t.Run("IsNullWhenNeitherTrackNorCollectionHasCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.setCover(playlist)
		f.add(album.ID, track)
		// Act
		got := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodGet, trackPath(track), nil, http.StatusOK))
		// Assert
		require.Contains(t, got, "display_cover_url")
		require.Nil(t, got["display_cover_url"])
		f.requireCovers(trackCoverData{ID: track}, playlist, album.ID)
	})
	t.Run("FallsBackToCollectionCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		cover := f.setCover(collectionPath(album.ID))
		want := trackCoverData{ID: track, DisplayCoverURL: cover}
		// Act
		added := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, membersPath(album.ID), map[string]any{"track_id": track}, http.StatusCreated))
		// Assert
		require.Equal(t, want, added)
		f.requireCovers(want, playlist, album.ID)
		edited := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "New", "artist": "Artist"}, http.StatusOK))
		require.Equal(t, want, edited)
		reordered := testkit.DecodeSuccess[ownerCoverData](t, testkit.Request(t, f.api, http.MethodPut, collectionPath(album.ID)+"/track-order", map[string]any{"track_ids": []string{track}}, http.StatusOK))
		require.Equal(t, ownerCoverData{CoverURL: cover, Tracks: []trackCoverData{want}}, reordered)
	})
	t.Run("PrefersOwnCoverUntilItIsRemoved", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		fallback := f.setCover(collectionPath(album.ID))
		f.add(album.ID, track)
		fileID := f.uploadCover(trackPath(track), coverWebP)
		// Act & Assert
		confirmed := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusOK))
		own := confirmed.CoverURL
		want := trackCoverData{ID: track, CoverURL: own, DisplayCoverURL: own}
		require.Equal(t, want, confirmed)
		f.requireCovers(want, playlist, album.ID)
		f.requireServed(fallback)
		f.removeCover(trackPath(track))
		f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: fallback}, playlist, album.ID)
	})
	t.Run("FollowsCollectionCoverChanges", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.add(album.ID, track)
		// Act & Assert
		for range 2 {
			cover := f.setCover(collectionPath(album.ID))
			f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: cover}, playlist, album.ID)
		}
		f.removeCover(collectionPath(album.ID))
		f.requireCovers(trackCoverData{ID: track}, playlist, album.ID)
	})
	t.Run("FollowsMembershipChangesAndKeepsCollectionFiles", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		playlist := f.playlist(track)
		fromCover, toCover := f.setCover(collectionPath(from.ID)), f.setCover(collectionPath(to.ID))
		f.add(from.ID, track)
		// Act & Assert
		moved := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, membersPath(to.ID), moveBody(track, from.ID), http.StatusCreated))
		want := trackCoverData{ID: track, DisplayCoverURL: toCover}
		require.Equal(t, want, moved)
		f.requireCovers(want, playlist, to.ID)
		f.remove(to.ID, track)
		f.requireCovers(trackCoverData{ID: track}, playlist, "")
		f.requireServed(fromCover)
		f.requireServed(toCover)
	})
	t.Run("ClearsFallbackAndKeepsOwnCoverWhenCollectionIsDeleted", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, plain, covered := f.collection("Night Drive"), f.track("Plain"), f.track("Covered")
		plainList, coveredList := f.playlist(plain), f.playlist(covered)
		f.setCover(collectionPath(album.ID))
		own := f.setCover(trackPath(covered))
		f.add(album.ID, plain)
		f.add(album.ID, covered)
		// Act
		deleteCollection(t, f.api, album.ID)
		// Assert
		f.requireCovers(trackCoverData{ID: plain}, plainList, "")
		f.requireCovers(trackCoverData{ID: covered, CoverURL: own, DisplayCoverURL: own}, coveredList, "")
		f.requireServed(own)
	})
	t.Run("TrackCoverChangesNeverClaimCollectionFile", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		fileID := f.uploadCover(collectionPath(album.ID), coverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), fileID), nil, http.StatusOK)
		f.add(album.ID, track)
		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest)
		f.removeCover(trackPath(track))
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track), nil, http.StatusNoContent)
		// Assert
		cover := getCollection(t, f.api, album.ID).CoverURL
		require.NotNil(t, cover)
		f.requireServed(cover)
	})
	t.Run("LeavesPlaylistCoverIndependent", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		bare, decorated := f.playlist(track), f.playlist(track)
		playlistCover := f.setCover(decorated)
		cover := f.setCover(collectionPath(album.ID))
		// Act
		f.add(album.ID, track)
		// Assert
		want := []trackCoverData{{ID: track, DisplayCoverURL: cover}}
		require.Equal(t, ownerCoverData{Tracks: want}, f.owner(bare))
		require.Equal(t, ownerCoverData{CoverURL: playlistCover, Tracks: want}, f.owner(decorated))
	})
}
