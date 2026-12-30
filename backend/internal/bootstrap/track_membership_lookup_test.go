package bootstrap_test

import (
	"net/http"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

// breakMembershipLookup makes every Collection membership lookup fail.
func (f membershipFixture) breakMembershipLookup() {
	f.t.Helper()
	f.exec(`ALTER TABLE collection_tracks RENAME TO unavailable_collection_tracks`)
}

func (f membershipFixture) stored(query string, args ...any) string {
	f.t.Helper()
	var value string
	require.NoError(f.t, f.app.Pool.QueryRow(query, args...).Scan(&value))
	return value
}

func TestTrackWriteWithFailedMembershipLookup(t *testing.T) {
	t.Run("DoesNotCreateTrack", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		f.breakMembershipLookup()
		// Act
		testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Opening", "artist": "Artist"}, http.StatusInternalServerError)
		// Assert
		require.Equal(t, "0", f.stored(`SELECT COUNT(*) FROM tracks`))
	})
	t.Run("DoesNotEditMetadata", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		track := f.track("Opening")
		f.breakMembershipLookup()
		// Act
		testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "Changed", "artist": "Artist"}, http.StatusInternalServerError)
		// Assert
		require.Equal(t, "Opening", f.stored(`SELECT title FROM tracks WHERE id = ?`, track))
	})
	t.Run("DoesNotConfirmCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), coverWebP)
		f.breakMembershipLookup()
		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusInternalServerError)
		// Assert
		require.Equal(t, "", f.stored(`SELECT COALESCE(cover_file_id, '') FROM tracks WHERE id = ?`, track))
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})
	t.Run("StillRecordsRejectedCover", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), nonSquareWebP)
		f.breakMembershipLookup()
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest))
		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, "rejected", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})
}

func TestPlaylistTracksMembership(t *testing.T) {
	t.Run("KeepsOrderAndEachTracksFallback", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, show := f.collection("Night Drive"), f.collection("Weekly Talk")
		albumCover, showCover := f.setCover(collectionPath(album.ID)), f.setCover(collectionPath(show.ID))
		song, episode, single := f.track("Song"), f.track("Episode"), f.track("Single")
		f.add(album.ID, song)
		f.add(show.ID, episode)
		playlist := f.playlist(song)
		for _, id := range []string{episode, single} {
			testkit.Request(t, f.api, http.MethodPost, playlist+"/tracks", map[string]any{"track_id": id}, http.StatusCreated)
		}
		testkit.Request(t, f.api, http.MethodPut, playlist+"/track-order", map[string]any{"track_ids": []string{single, episode, song}}, http.StatusOK)
		// Act
		got := f.owner(playlist)
		// Assert
		require.Equal(t, []trackCoverData{{ID: single}, {ID: episode, DisplayCoverURL: showCover}, {ID: song, DisplayCoverURL: albumCover}}, got.Tracks)
	})
}
