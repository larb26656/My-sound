package bootstrap_test

import (
	"net/http"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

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
