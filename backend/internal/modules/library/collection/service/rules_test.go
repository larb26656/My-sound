package service

import (
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	trackapi "github.com/larb26656/My-sound/backend/internal/modules/library/track/api"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/sort"
	"github.com/stretchr/testify/require"
)

func TestEditCollectionValidationAndOwnership(t *testing.T) {
	now := time.Now().UTC()
	c := &model.Collection{Name: "original", Type: model.Album}
	desc := "  details  "
	require.NoError(t, editCollection(c, "  Name  ", &desc, model.Show, now))
	desc = "changed"
	require.Equal(t, "Name", c.Name)
	require.Equal(t, "details", *c.Description)
	before := *c
	require.Error(t, editCollection(c, " ", nil, model.Album, now))
	require.Equal(t, before, *c)
	require.Error(t, editCollection(c, "Name", nil, "invalid", now))
	require.Equal(t, before, *c)
	require.Error(t, editCollection(c, strings.Repeat("界", 201), nil, model.Album, now))
	long := strings.Repeat("界", 1001)
	require.Error(t, editCollection(c, "Name", &long, model.Album, now))
	blank := "  "
	require.NoError(t, editCollection(c, strings.Repeat("界", 200), &blank, model.Album, now))
	require.Nil(t, c.Description)
}

func TestAdmissionAndReorder(t *testing.T) {
	now := time.Now().UTC()
	dest := &model.Collection{ID: "b"}
	current := &model.Collection{ID: "a", Name: "Album", Type: model.Album}
	members := []model.Membership{{TrackID: "one", CollectionID: "b", Position: 3, AddedAt: now}}
	_, err := admitTrack(dest, admission{TrackID: "two"}, members, now)
	require.Error(t, err)
	_, err = admitTrack(dest, admission{TrackID: "two", Ready: true, MoveFromID: "old"}, members, now)
	require.Error(t, err)
	_, err = admitTrack(dest, admission{TrackID: "two", Ready: true, Current: dest}, members, now)
	require.Error(t, err)
	_, err = admitTrack(dest, admission{TrackID: "two", Ready: true, Current: current}, members, now)
	var failure *apperr.AppError
	require.ErrorAs(t, err, &failure)
	require.Equal(t, ErrTrackInAnotherCollection.Code, failure.Code)
	member, err := admitTrack(dest, admission{TrackID: "two", Ready: true, Current: current, MoveFromID: "a"}, members, now)
	require.NoError(t, err)
	require.Equal(t, 4, member.Position)
	require.Equal(t, now, member.AddedAt)
	members = append(members, member)
	reordered, err := reorderTracks(members, []string{"two", "one"})
	require.NoError(t, err)
	require.Equal(t, 0, reordered[0].Position)
	require.Equal(t, now, reordered[0].AddedAt)
	require.Equal(t, 3, members[0].Position)
	for _, ids := range [][]string{{"one"}, {"one", "one"}, {"one", "unknown"}} {
		_, err = reorderTracks(members, ids)
		require.Error(t, err)
	}
}

func TestSortUsesTrackIDAsDeterministicTieBreaker(t *testing.T) {
	tracks := []MemberTrack{{Track: trackapi.CollectionTrack{ID: "b", Title: "A"}}, {Track: trackapi.CollectionTrack{ID: "a", Title: "a"}}}
	(TrackSort{TitleSort: sort.Asc}).apply(tracks)
	require.Equal(t, "a", tracks[0].Track.ID)
	require.Error(t, (TrackSort{TitleSort: "invalid"}).validate())
}
