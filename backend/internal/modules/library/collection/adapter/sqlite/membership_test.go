package sqlite

import (
	"testing"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/model"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

func (f fixture) track(id string) {
	f.t.Helper()
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,'Artist',?,0,'draft',1,1)`, id, id, id)
}

func (f fixture) membership(collectionID, trackID string, position int) model.Membership {
	f.t.Helper()
	membership := model.Membership{TrackID: trackID, CollectionID: collectionID, Position: position, AddedAt: createdAt}
	return membership
}

func (f fixture) member(collectionID, trackID string, position int) model.Membership {
	f.t.Helper()
	membership := f.membership(collectionID, trackID, position)
	require.NoError(f.t, f.repo.AddMembership(f.ctx, membership))
	return membership
}

func (f fixture) members(collectionID string) []model.Membership {
	f.t.Helper()
	members, err := f.repo.ListMemberships(f.ctx, collectionID)
	require.NoError(f.t, err)
	return members
}

func TestAddMembership(t *testing.T) {
	t.Run("RejectsSecondMembershipOfTrack", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.collection("b", createdAt)
		f.track("t1")
		first := f.member("a", "t1", 0)
		// Act
		err := f.repo.AddMembership(f.ctx, f.membership("b", "t1", 0))
		// Assert
		requireCode(t, err, apperr.ResourceConflict)
		require.Equal(t, []model.Membership{first}, f.members("a"))
		require.Empty(t, f.members("b"))
	})
	for name, ids := range map[string][2]string{"UnknownTrack": {"a", "missing"}, "UnknownCollection": {"missing", "t1"}} {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Arrange
			f := newFixture(t)
			f.collection("a", createdAt)
			f.track("t1")
			// Act
			err := f.repo.AddMembership(f.ctx, f.membership(ids[0], ids[1], 0))
			// Assert
			require.ErrorContains(t, err, "FOREIGN KEY constraint failed")
		})
	}
	t.Run("StorageRejectsNegativePosition", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		// Act
		_, err := f.db.Exec(`INSERT INTO collection_tracks (track_id, collection_id, position, added_at) VALUES ('t1', 'a', -1, 1)`)
		// Assert
		require.ErrorContains(t, err, "CHECK constraint failed")
	})
}

func TestListMemberships(t *testing.T) {
	t.Run("ReturnsOwnMembersByPositionThenTrackID", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.collection("b", createdAt)
		for _, id := range []string{"t1", "t2", "t3", "t4"} {
			f.track(id)
		}
		last := f.member("a", "t1", 5)
		second := f.member("a", "t3", 1)
		first := f.member("a", "t2", 1)
		f.member("b", "t4", 0)
		// Act
		got, err := f.repo.ListMemberships(f.ctx, "a")
		// Assert
		require.NoError(t, err)
		require.Equal(t, []model.Membership{first, second, last}, got)
	})
	t.Run("DropsMembershipOfDeletedTrack", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		f.member("a", "t1", 0)
		f.exec(`DELETE FROM tracks WHERE id = 't1'`)
		// Act
		got, err := f.repo.ListMemberships(f.ctx, "a")
		// Assert
		require.NoError(t, err)
		require.Empty(t, got)
	})
}

func TestCollectionsOfTracks(t *testing.T) {
	t.Run("ReturnsCollectionsOfRequestedMembers", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		a, b := f.collection("a", createdAt), f.collection("b", createdAt)
		for _, id := range []string{"t1", "t2", "t3", "t4"} {
			f.track(id)
		}
		f.member("a", "t1", 0)
		f.member("b", "t2", 0)
		f.member("b", "t4", 1)
		// Act
		got, err := f.repo.CollectionsOfTracks(f.ctx, []string{"t1", "t2", "t3"})
		// Assert
		require.NoError(t, err)
		require.Equal(t, map[string]*model.Collection{"t1": a, "t2": b}, got)
	})
}

func TestRemoveMembership(t *testing.T) {
	t.Run("RemovesMembership", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		f.member("a", "t1", 0)
		// Act
		err := f.repo.RemoveMembership(f.ctx, "a", "t1")
		// Assert
		require.NoError(t, err)
		require.Empty(t, f.members("a"))
	})
	t.Run("ReturnsNotFoundForAnotherCollection", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.collection("b", createdAt)
		f.track("t1")
		kept := f.member("a", "t1", 0)
		// Act
		err := f.repo.RemoveMembership(f.ctx, "b", "t1")
		// Assert
		requireCode(t, err, apperr.ResourceNotFound)
		require.Equal(t, []model.Membership{kept}, f.members("a"))
	})
}

func TestUpdateMembershipPositions(t *testing.T) {
	t.Run("StoresNewOrder", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		f.track("t2")
		members := []model.Membership{f.member("a", "t1", 0), f.member("a", "t2", 1)}
		reordered := []model.Membership{members[1], members[0]}
		reordered[0].Position, reordered[1].Position = 0, 1
		// Act
		err := f.repo.UpdateMembershipPositions(f.ctx, reordered)
		// Assert
		require.NoError(t, err)
		require.Equal(t, reordered, f.members("a"))
	})
	t.Run("ReturnsConflictWhenMembershipIsGone", func(t *testing.T) {
		// Arrange
		f := newFixture(t)
		f.collection("a", createdAt)
		f.track("t1")
		// Act
		err := f.repo.UpdateMembershipPositions(f.ctx, []model.Membership{f.membership("a", "t1", 0)})
		// Assert
		requireCode(t, err, apperr.ResourceConflict)
	})
}

func TestRejectsInvalidPersistedMembership(t *testing.T) {
	f := newFixture(t)
	f.collection("a", createdAt)
	f.track("t1")
	f.exec(`PRAGMA ignore_check_constraints = ON`)
	f.exec(`INSERT INTO collection_tracks(track_id,collection_id,position,added_at) VALUES ('t1','a',-1,1)`)
	_, err := f.repo.ListMemberships(f.ctx, "a")
	require.ErrorContains(t, err, "invalid membership position")
}
