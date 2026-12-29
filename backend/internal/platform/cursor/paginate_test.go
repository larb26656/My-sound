package cursor_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/platform/apperr"
	"github.com/larb26656/My-sound/backend/internal/platform/cursor"
	"github.com/stretchr/testify/require"
)

type unencodablePosition struct {
	Value chan int `json:"value"`
}

func (unencodablePosition) ValidateCursor() error { return nil }

type testPosition struct {
	ID int `json:"id"`
}

func (p testPosition) ValidateCursor() error {
	if p.ID <= 0 {
		return errors.New("invalid ID")
	}
	return nil
}

func TestPaginate(t *testing.T) {
	t.Run("ReturnsPagesAtItemCountBoundaries", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			items    []int
			want     []int
			wantNext bool
		}{
			{name: "empty", items: []int{}, want: []int{}},
			{name: "under page size", items: []int{1}, want: []int{1}},
			{name: "exact page size", items: []int{1, 2}, want: []int{1, 2}},
			{name: "one extra item", items: []int{1, 2, 3}, want: []int{1, 2}, wantNext: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				// Arrange
				fetch := func(position *testPosition, limit int) ([]int, error) {
					require.Nil(t, position)
					require.Equal(t, 3, limit)
					return tc.items, nil
				}
				// Act
				items, next, err := cursor.Paginate("", 2, fetch, func(id int) testPosition { return testPosition{ID: id} })
				// Assert
				require.NoError(t, err)
				require.Equal(t, tc.want, items)
				if tc.wantNext {
					var payload struct {
						Version  int          `json:"version"`
						Position testPosition `json:"position"`
					}
					require.NoError(t, cursor.Decode(next, &payload))
					require.Equal(t, 1, payload.Version)
					require.Equal(t, testPosition{ID: 2}, payload.Position)
				} else {
					require.Empty(t, next)
				}
			})
		}
	})
	t.Run("ContinuesAfterLastReturnedItem", func(t *testing.T) {
		// Arrange
		fetch := func(position *testPosition, limit int) ([]int, error) {
			start := 1
			if position != nil {
				start = position.ID + 1
			}
			items := []int{}
			for id := start; id <= 3 && len(items) < limit; id++ {
				items = append(items, id)
			}
			return items, nil
		}
		positionOf := func(id int) testPosition { return testPosition{ID: id} }
		// Act
		first, next, err := cursor.Paginate("", 2, fetch, positionOf)
		require.NoError(t, err)
		second, last, err := cursor.Paginate(next, 2, fetch, positionOf)
		// Assert
		require.NoError(t, err)
		require.Equal(t, []int{1, 2}, first)
		require.NotEmpty(t, next)
		require.Equal(t, []int{3}, second)
		require.Empty(t, last)
	})
	t.Run("RejectsInvalidInputsBeforeFetching", func(t *testing.T) {
		// Arrange
		badPosition, err := cursor.Encode(map[string]any{"version": 1, "position": map[string]int{"id": 0}})
		require.NoError(t, err)
		badVersion, err := cursor.Encode(map[string]any{"version": 2, "position": map[string]int{"id": 1}})
		require.NoError(t, err)
		missingPosition, err := cursor.Encode(map[string]any{"version": 1})
		require.NoError(t, err)
		fetch := func(*testPosition, int) ([]int, error) { t.Fatal("unexpected fetch"); return nil, nil }
		positionOf := func(id int) testPosition { return testPosition{ID: id} }
		for _, tc := range []struct {
			token string
			size  int
		}{{"", -1}, {"", 0}, {"", 101}, {"bad", 1}, {badPosition, 1}, {badVersion, 1}, {missingPosition, 1}} {
			// Act
			_, _, err := cursor.Paginate(tc.token, tc.size, fetch, positionOf)
			// Assert
			var failure *apperr.AppError
			require.ErrorAs(t, err, &failure)
			require.Equal(t, apperr.InvalidInput.Code, failure.Code)
		}
	})
	t.Run("AcceptsPageSizeBoundaries", func(t *testing.T) {
		for _, size := range []int{1, 100} {
			t.Run(fmt.Sprint(size), func(t *testing.T) {
				// Arrange
				fetch := func(position *testPosition, limit int) ([]int, error) {
					require.Nil(t, position)
					require.Equal(t, size+1, limit)
					return nil, nil
				}
				// Act
				items, next, err := cursor.Paginate("", size, fetch, func(id int) testPosition { return testPosition{ID: id} })
				// Assert
				require.NoError(t, err)
				require.Empty(t, items)
				require.Empty(t, next)
			})
		}
	})
	t.Run("PreservesEncodingErrors", func(t *testing.T) {
		// Arrange
		fetch := func(*unencodablePosition, int) ([]int, error) { return []int{1, 2}, nil }
		// Act
		items, next, err := cursor.Paginate("", 1, fetch, func(int) unencodablePosition { return unencodablePosition{} })
		// Assert
		var unsupported *json.UnsupportedTypeError
		require.ErrorAs(t, err, &unsupported)
		require.Nil(t, items)
		require.Empty(t, next)
	})
	t.Run("PreservesFetchErrors", func(t *testing.T) {
		// Arrange
		expected := errors.New("repository failed")
		// Act
		_, _, err := cursor.Paginate("", 1, func(*testPosition, int) ([]int, error) { return nil, expected }, func(id int) testPosition { return testPosition{ID: id} })
		// Assert
		require.ErrorIs(t, err, expected)
	})
}
