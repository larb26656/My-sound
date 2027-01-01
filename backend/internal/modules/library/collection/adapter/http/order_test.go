package http_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func orderPath(collectionID string) string {
	return collectionsPath + "/" + collectionID + "/track-order"
}

func orderBody(ids ...string) map[string]any {
	return map[string]any{"track_ids": append([]string{}, ids...)}
}

func (f collectionHTTPFixture) reorder(collectionID string, ids ...string) collectionDetailData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionDetailData](f.t, testkit.Request(f.t, f.router, http.MethodPut, orderPath(collectionID), orderBody(ids...), http.StatusOK))
}

func (f collectionHTTPFixture) populate(collectionID string, titles ...string) []string {
	f.t.Helper()
	ids := make([]string, 0, len(titles))
	for _, title := range titles {
		id := f.track(title)
		f.add(collectionID, id)
		ids = append(ids, id)
	}
	return ids
}

func TestReorderCollectionTracks(t *testing.T) {
	t.Run("should persist the new order and keep added times", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		ids := f.populate(album.ID, "A", "B", "C")
		before := f.members(album.ID)

		// Act
		reordered := f.reorder(album.ID, ids[2], ids[0], ids[1])

		// Assert
		require.Equal(t, album.ID, reordered.ID)
		want := []collectionTrackData{before[2], before[0], before[1]}
		for i := range want {
			want[i].Position = i
		}
		require.Equal(t, want, reordered.Tracks)
		require.Equal(t, want, f.members(album.ID))
	})

	t.Run("should append later additions after reordered tracks", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		ids := f.populate(album.ID, "A", "B")
		f.reorder(album.ID, ids[1], ids[0])
		later := f.track("C")

		// Act
		f.add(album.ID, later)

		// Assert
		require.Equal(t, []string{ids[1], ids[0], later}, f.memberIDs(album.ID))
	})

	t.Run("should accept an empty order for an empty collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")

		// Act
		reordered := f.reorder(album.ID)

		// Assert
		require.NotNil(t, reordered.Tracks)
		require.Empty(t, reordered.Tracks)
	})

	mismatches := map[string]func(ids []string, outsider string) []string{
		"missing track":   func(ids []string, _ string) []string { return ids[:1] },
		"duplicate track": func(ids []string, _ string) []string { return []string{ids[1], ids[1]} },
		"foreign track":   func(ids []string, outsider string) []string { return []string{ids[1], outsider} },
		"extra track":     func(ids []string, outsider string) []string { return []string{ids[1], ids[0], outsider} },
	}
	for name, order := range mismatches {
		t.Run("should reject a "+name, func(t *testing.T) {
			// Arrange
			f := newCollectionRouter(t)
			album, other := f.collection("Night Drive"), f.collection("Other")
			ids := f.populate(album.ID, "A", "B")
			outsider := f.populate(other.ID, "C")[0]

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, f.router, http.MethodPut, orderPath(album.ID), orderBody(order(ids, outsider)...), http.StatusConflict))

			// Assert
			require.Equal(t, "CONFLICT", failure.Code)
			require.Equal(t, ids, f.memberIDs(album.ID))
		})
	}

	t.Run("should reject a missing order", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.router, http.MethodPut, orderPath(album.ID), map[string]any{}, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should return not found for an unknown collection", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.router, http.MethodPut, orderPath("missing"), orderBody(), http.StatusNotFound))

		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})

	t.Run("should keep the previous order when saving fails", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		ids := f.populate(album.ID, "A", "B", "C")
		before := f.members(album.ID)
		f.exec(`CREATE TRIGGER reject_order BEFORE UPDATE ON collection_tracks WHEN NEW.position = 2 BEGIN SELECT RAISE(ABORT, 'order failed'); END`)

		// Act
		testkit.Request(t, f.router, http.MethodPut, orderPath(album.ID), orderBody(ids[2], ids[1], ids[0]), http.StatusInternalServerError)

		// Assert
		require.Equal(t, before, f.members(album.ID))
	})
}

func (f collectionHTTPFixture) sorted(collectionID, query string) []collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionDetailData](f.t, testkit.Request(f.t, f.router, http.MethodGet, collectionsPath+"/"+collectionID+"?pageSize=100&"+query, nil, http.StatusOK)).Tracks
}

func (f collectionHTTPFixture) sortedIDs(collectionID, query string) []string {
	f.t.Helper()
	ids := []string{}
	for _, member := range f.sorted(collectionID, query) {
		ids = append(ids, member.ID)
	}
	return ids
}

func (f collectionHTTPFixture) setSortValues(trackID string, duration int, addedAt int64) {
	f.t.Helper()
	f.exec(`UPDATE tracks SET duration_seconds = ? WHERE id = ?`, duration, trackID)
	f.exec(`UPDATE collection_tracks SET added_at = ? WHERE track_id = ?`, addedAt, trackID)
}

func TestSortCollectionTracks(t *testing.T) {
	cases := []struct {
		query string
		want  []string
	}{
		{"titleSort=asc", []string{"alpha", "Bravo", "Charlie"}},
		{"titleSort=desc", []string{"Charlie", "Bravo", "alpha"}},
		{"addedAtSort=asc", []string{"Charlie", "Bravo", "alpha"}},
		{"addedAtSort=desc", []string{"alpha", "Bravo", "Charlie"}},
		{"durationSort=asc", []string{"Bravo", "Charlie", "alpha"}},
		{"durationSort=desc", []string{"alpha", "Charlie", "Bravo"}},
	}
	for _, tc := range cases {
		t.Run("should order by "+tc.query, func(t *testing.T) {
			// Arrange
			f := newCollectionRouter(t)
			album := f.collection("Night Drive")
			ids := f.populate(album.ID, "Bravo", "alpha", "Charlie")
			f.setSortValues(ids[0], 60, 200)
			f.setSortValues(ids[1], 300, 300)
			f.setSortValues(ids[2], 180, 100)

			// Act
			sorted := f.sorted(album.ID, tc.query)

			// Assert
			titles := []string{}
			for _, member := range sorted {
				titles = append(titles, member.Title)
			}
			require.Equal(t, tc.want, titles)
		})
	}

	for _, field := range []string{"titleSort", "addedAtSort", "durationSort"} {
		for _, direction := range []string{"asc", "desc"} {
			query := field + "=" + direction
			t.Run("should break ties by ID for "+query, func(t *testing.T) {
				// Arrange
				f := newCollectionRouter(t)
				album := f.collection("Night Drive")
				ids := f.populate(album.ID, "Same", "Same", "Same", "Same")
				f.exec(`UPDATE collection_tracks SET added_at = 100`)
				want := slices.Sorted(slices.Values(ids))
				manual := slices.Clone(want)
				slices.Reverse(manual)
				f.reorder(album.ID, manual...)

				// Act
				got := f.sortedIDs(album.ID, query)

				// Assert
				require.Equal(t, want, got)
			})
		}
	}

	t.Run("should apply fixed priority with mixed directions", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		ids := f.populate(album.ID, "A", "B", "A", "A")
		f.setSortValues(ids[0], 300, 100)
		f.setSortValues(ids[1], 10, 900)
		f.setSortValues(ids[2], 200, 500)
		f.setSortValues(ids[3], 100, 500)

		// Act
		got := f.sortedIDs(album.ID, "durationSort=asc&addedAtSort=desc&titleSort=asc")

		// Assert
		require.Equal(t, []string{ids[3], ids[2], ids[0], ids[1]}, got)
	})

	t.Run("should leave the manual order unchanged", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		album := f.collection("Night Drive")
		f.populate(album.ID, "Zulu", "Alpha")
		before := f.members(album.ID)

		// Act
		sorted := f.sorted(album.ID, "titleSort=asc")

		// Assert
		require.Equal(t, []collectionTrackData{before[1], before[0]}, sorted)
		require.Equal(t, before, f.members(album.ID))
	})

	t.Run("should list a readded show track as newest", func(t *testing.T) {
		// Arrange
		f := newCollectionRouter(t)
		show := createCollection(t, f.router, map[string]any{"name": "Weekly Talk", "type": "show"})
		ids := f.populate(show.ID, "Pilot", "Second", "Third")
		for i, id := range ids {
			f.setSortValues(id, 60, int64(100+i))
		}
		require.Equal(t, []string{ids[2], ids[1], ids[0]}, f.sortedIDs(show.ID, "addedAtSort=desc"))
		f.remove(show.ID, ids[0])

		// Act
		f.add(show.ID, ids[0])

		// Assert
		require.Equal(t, []string{ids[0], ids[2], ids[1]}, f.sortedIDs(show.ID, "addedAtSort=desc"))
	})

	for _, field := range []string{"titleSort", "addedAtSort", "durationSort"} {
		t.Run("should reject an invalid direction for "+field, func(t *testing.T) {
			// Arrange
			f := newCollectionRouter(t)
			album := f.collection("Night Drive")

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, f.router, http.MethodGet, collectionsPath+"/"+album.ID+"?"+field+"=sideways", nil, http.StatusBadRequest))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		})
	}
}
