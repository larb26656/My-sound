package service

import (
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/playlist/model"
	"github.com/stretchr/testify/require"
)

func TestPlaylistRules(t *testing.T) {
	now := time.Date(2024, 1, 1, 1, 0, 0, 0, time.FixedZone("offset", 3600))
	p := &model.Playlist{}
	require.NoError(t, editPlaylist(p, "  Mix  ", nil, now))
	require.Equal(t, "Mix", p.Name)
	require.Equal(t, now.UTC(), p.UpdatedAt)
	description := "original"
	require.NoError(t, editPlaylist(p, "Mix", &description, now))
	description = "changed"
	require.Equal(t, "original", *p.Description)
	require.Error(t, editPlaylist(p, "  ", nil, now))
	require.Error(t, editPlaylist(p, strings.Repeat("界", 201), nil, now))
	require.NoError(t, editPlaylist(p, strings.Repeat("界", 200), nil, now))
	require.NoError(t, addTrack(p, "a", now))
	require.NoError(t, addTrack(p, "b", now))
	require.Error(t, addTrack(p, "a", now))
	require.Error(t, reorderTracks(p, []string{"a", "a"}, now))
	require.Error(t, reorderTracks(p, []string{"a"}, now))
	require.Equal(t, []string{"a", "b"}, p.TrackIDs)
	order := []string{"b", "a"}
	require.NoError(t, reorderTracks(p, order, now))
	order[0] = "changed"
	require.Equal(t, []string{"b", "a"}, p.TrackIDs)
	require.NoError(t, removeTrack(p, "b", now))
	require.Equal(t, []string{"a"}, p.TrackIDs)
	require.Error(t, removeTrack(p, "b", now))
}
