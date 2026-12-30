package domain_test

import (
	"testing"

	"github.com/larb26656/My-sound/backend/internal/modules/library/collection/domain"
	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/stretchr/testify/require"
)

func TestReorderTracks(t *testing.T) {
	t.Run("RenumbersPositionsAndKeepsAddedTimes", func(t *testing.T) {
		// Arrange
		collection := newCollection(t, "Night Drive")
		a, b := member(t, collection, "a", 1), member(t, collection, "b", 4)
		// Act
		got, err := collection.ReorderTracks([]domain.Membership{a, b}, []string{"b", "a"})
		// Assert
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Equal(t, "b", got[0].TrackID())
		require.Equal(t, 0, got[0].Position())
		require.Equal(t, b.AddedAt(), got[0].AddedAt())
		require.Equal(t, "a", got[1].TrackID())
		require.Equal(t, 1, got[1].Position())
		require.Equal(t, a.AddedAt(), got[1].AddedAt())
	})
	invalid := map[string][]string{
		"MissingTrack":   {"a"},
		"ExtraTrack":     {"a", "b", "c"},
		"DuplicateTrack": {"a", "a"},
		"UnknownTrack":   {"a", "c"},
	}
	for name, order := range invalid {
		t.Run("Rejects"+name, func(t *testing.T) {
			// Arrange
			collection := newCollection(t, "Night Drive")
			members := []domain.Membership{member(t, collection, "a", 0), member(t, collection, "b", 1)}
			// Act
			_, err := collection.ReorderTracks(members, order)
			// Assert
			requireCode(t, err, apperr.ResourceConflict)
		})
	}
}
