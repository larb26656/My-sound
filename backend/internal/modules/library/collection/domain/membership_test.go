package domain_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

func member(t *testing.T, collection *domain.Collection, trackID string, position int) domain.Membership {
	t.Helper()
	membership, err := domain.RestoreMembership(domain.StoredMembership{TrackID: trackID, CollectionID: collection.ID(), Position: position, AddedAt: createdAt.Add(time.Duration(position) * time.Minute)})
	require.NoError(t, err)
	return membership
}

func TestAdmitTrack(t *testing.T) {
	addedAt := createdAt.Add(time.Hour)
	t.Run("PlacesFirstTrackAtStart", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		// Act
		got, err := collection.AdmitTrack(domain.Admission{TrackID: "track", Ready: true}, nil, addedAt.In(time.FixedZone("ICT", 7*60*60)))
		// Assert
		require.NoError(t, err)
		require.Equal(t, "track", got.TrackID())
		require.Equal(t, collection.ID(), got.CollectionID())
		require.Equal(t, 0, got.Position())
		require.Equal(t, addedAt, got.AddedAt())
	})
	t.Run("AppendsAfterHighestPosition", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		members := []domain.Membership{member(t, collection, "a", 5), member(t, collection, "b", 2)}
		// Act
		got, err := collection.AdmitTrack(domain.Admission{TrackID: "track", Ready: true}, members, addedAt)
		// Assert
		require.NoError(t, err)
		require.Equal(t, 6, got.Position())
	})
	t.Run("AdmitsExplicitMove", func(t *testing.T) {
		// Arrange
		from, to := newCollection(t, "From"), newCollection(t, "To")
		// Act
		got, err := to.AdmitTrack(domain.Admission{TrackID: "track", Ready: true, Current: from, MoveFromID: from.ID()}, nil, addedAt)
		// Assert
		require.NoError(t, err)
		require.Equal(t, to.ID(), got.CollectionID())
		require.Equal(t, addedAt, got.AddedAt())
	})
	for name, moveFrom := range map[string]string{"ImplicitMove": "", "MoveFromWrongCollection": "elsewhere"} {
		t.Run("Rejects"+name+"AndNamesCurrentCollection", func(t *testing.T) {
			// Arrange
			from, to := newCollection(t, "From"), newCollection(t, "To")
			// Act
			_, err := to.AdmitTrack(domain.Admission{TrackID: "track", Ready: true, Current: from, MoveFromID: moveFrom}, nil, addedAt)
			// Assert
			requireCode(t, err, domain.ErrTrackInAnotherCollection)
			var failure *apperr.AppError
			require.ErrorAs(t, err, &failure)
			detail, err := json.Marshal(failure.Detail)
			require.NoError(t, err)
			require.JSONEq(t, `{"collection":{"id":"`+from.ID()+`","name":"From","type":"album"}}`, string(detail))
		})
	}
	conflicts := map[string]func(*domain.Collection) domain.Admission{
		"TrackThatIsNotReady": func(*domain.Collection) domain.Admission {
			return domain.Admission{TrackID: "track"}
		},
		"ExistingMember": func(c *domain.Collection) domain.Admission {
			return domain.Admission{TrackID: "track", Ready: true, Current: c}
		},
		"MoveOfTrackWithoutCollection": func(*domain.Collection) domain.Admission {
			return domain.Admission{TrackID: "track", Ready: true, MoveFromID: "elsewhere"}
		},
	}
	for name, admission := range conflicts {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Arrange
			collection := newCollection(t, "Night Drive")
			// Act
			_, err := collection.AdmitTrack(admission(collection), nil, addedAt)
			// Assert
			requireCode(t, err, apperr.ResourceConflict)
		})
	}
}

func TestRestoreMembership(t *testing.T) {
	t.Run("RestoresStoredState", func(t *testing.T) {
		// Arrange
		stored := domain.StoredMembership{TrackID: "track", CollectionID: "collection", Position: 3, AddedAt: createdAt}
		// Act
		got, err := domain.RestoreMembership(stored)
		// Assert
		require.NoError(t, err)
		require.Equal(t, stored, domain.StoredMembership{TrackID: got.TrackID(), CollectionID: got.CollectionID(), Position: got.Position(), AddedAt: got.AddedAt()})
	})
	invalid := map[string]domain.StoredMembership{
		"BlankTrackID":      {CollectionID: "collection"},
		"BlankCollectionID": {TrackID: "track"},
		"NegativePosition":  {TrackID: "track", CollectionID: "collection", Position: -1},
	}
	for name, stored := range invalid {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Act
			_, err := domain.RestoreMembership(stored)
			// Assert
			require.Error(t, err)
		})
	}
}
