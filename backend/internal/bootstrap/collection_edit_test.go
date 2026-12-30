package bootstrap_test

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func editCollection(t *testing.T, api http.Handler, id string, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/"+id, body, http.StatusOK))
}

func getCollection(t *testing.T, api http.Handler, id string) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/"+id, nil, http.StatusOK))
}

func TestEditCollection(t *testing.T) {
	t.Run("PersistsEditedNameDescriptionAndType", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})
		// Act
		edited := editCollection(t, api, created.ID, map[string]any{"name": " Night Talk ", "description": " Late interviews ", "type": "show"})
		// Assert
		description := "Late interviews"
		want := collectionData{ID: created.ID, Name: "Night Talk", Description: &description, Type: "show"}
		require.Equal(t, want, edited)
		require.Equal(t, want, getCollection(t, api, created.ID))
	})
	t.Run("KeepsOmittedFields", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		created := createCollection(t, api, map[string]any{"name": "Weekly Talk", "description": "Interviews", "type": "show"})
		// Act
		edited := editCollection(t, api, created.ID, map[string]any{"name": "Daily Talk"})
		// Assert
		want := created
		want.Name = "Daily Talk"
		require.Equal(t, want, edited)
		require.Equal(t, want, getCollection(t, api, created.ID))
	})
	for name, cleared := range map[string]any{"Null": nil, "Blank": "  "} {
		t.Run("ClearsDescriptionWhen"+name, func(t *testing.T) {
			// Arrange
			_, api := newCollectionAPI(t)
			created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})
			// Act
			edited := editCollection(t, api, created.ID, map[string]any{"description": cleared})
			// Assert
			want := created
			want.Description = nil
			require.Equal(t, want, edited)
			require.Equal(t, want, getCollection(t, api, created.ID))
		})
	}
	t.Run("RecordsUpdateTimeAndKeepsCreationTime", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		f.exec(`UPDATE collections SET created_at = 0, updated_at = 0 WHERE id = ?`, album.ID)
		before := time.Now()
		// Act
		editCollection(t, f.api, album.ID, map[string]any{"name": "Morning Drive"})
		// Assert
		got := testkit.DecodeSuccess[struct {
			CreatedAt time.Time `json:"created_at"`
			UpdatedAt time.Time `json:"updated_at"`
		}](t, testkit.Request(t, f.api, http.MethodGet, collectionsPath+"/"+album.ID, nil, http.StatusOK))
		require.True(t, got.CreatedAt.Equal(time.Unix(0, 0)))
		require.WithinRange(t, got.UpdatedAt, before, time.Now())
	})
	for _, change := range [][2]string{{"album", "show"}, {"show", "album"}} {
		t.Run("KeepsMembershipOrderAndAddedTimesFrom"+change[0]+"To"+change[1], func(t *testing.T) {
			// Arrange
			f := newMembershipFixture(t)
			collection := createCollection(t, f.api, map[string]any{"name": "Mix", "type": change[0]})
			first, second, third := f.track("C"), f.track("A"), f.track("B")
			f.add(collection.ID, first)
			f.add(collection.ID, second)
			f.add(collection.ID, third)
			// Manual order differs from both title and added order.
			f.exec(`UPDATE collection_tracks SET position = 7, added_at = 2000000000 WHERE track_id = ?`, first)
			f.exec(`UPDATE collection_tracks SET added_at = 3000000000 WHERE track_id = ?`, second)
			f.exec(`UPDATE collection_tracks SET added_at = 1000000000 WHERE track_id = ?`, third)
			before := f.membersInManualOrder(collection.ID)
			require.Len(t, before, 3)
			// Act
			editCollection(t, f.api, collection.ID, map[string]any{"type": change[1]})
			// Assert
			require.Equal(t, before, f.membersInManualOrder(collection.ID))
			got := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks/"+first, nil, http.StatusOK))
			require.Equal(t, &trackCollectionData{ID: collection.ID, Name: "Mix", Type: change[1]}, got.Collection)
		})
	}
	invalid := map[string]map[string]any{
		"UnknownType":          {"name": "Changed", "type": "general"},
		"EmptyType":            {"name": "Changed", "type": ""},
		"BlankName":            {"name": "  ", "type": "show"},
		"LongName":             {"name": strings.Repeat("a", 201), "type": "show"},
		"LongDescription":      {"name": "Changed", "description": strings.Repeat("a", 1001)},
		"NonStringDescription": {"name": "Changed", "description": 1},
	}
	for name, body := range invalid {
		t.Run("Rejects"+name+"AndKeepsCollection", func(t *testing.T) {
			// Arrange
			_, api := newCollectionAPI(t)
			created := createCollection(t, api, map[string]any{"name": "Night Drive", "description": "Late songs", "type": "album"})
			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/"+created.ID, body, http.StatusBadRequest))
			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
			require.Equal(t, created, getCollection(t, api, created.ID))
		})
	}
	t.Run("ReturnsNotFoundWhenCollectionDoesNotExist", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodPatch, collectionsPath+"/missing", map[string]any{"name": "New"}, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}

// membersInManualOrder ignores the display order chosen for the response.
func (f membershipFixture) membersInManualOrder(collectionID string) []collectionTrackData {
	f.t.Helper()
	members := f.members(collectionID)
	slices.SortFunc(members, func(a, b collectionTrackData) int { return cmp.Compare(a.Position, b.Position) })
	return members
}

func deleteCollection(t *testing.T, api http.Handler, id string) {
	t.Helper()
	testkit.Request(t, api, http.MethodDelete, collectionsPath+"/"+id, nil, http.StatusNoContent)
}

func TestDeleteCollection(t *testing.T) {
	t.Run("RemovesOnlyThatCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, other := f.collection("Night Drive"), f.collection("Morning")
		// Act
		deleteCollection(t, f.api, album.ID)
		// Assert
		missing := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodGet, collectionsPath+"/"+album.ID, nil, http.StatusNotFound))
		require.Equal(t, "NOT_FOUND", missing.Code)
		require.Equal(t, []collectionData{other}, listCollections(t, f.api))
	})
	t.Run("DetachesAndKeepsTracks", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, other := f.collection("Night Drive"), f.collection("Morning")
		first, second, elsewhere := f.track("Opening"), f.track("Closing"), f.track("Elsewhere")
		f.add(album.ID, first)
		f.add(album.ID, second)
		kept := f.add(other.ID, elsewhere)
		// Act
		deleteCollection(t, f.api, album.ID)
		// Assert
		listed := testkit.DecodeSuccess[[]trackMembershipData](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
		require.ElementsMatch(t, []trackMembershipData{
			{ID: first},
			{ID: second},
			{ID: elsewhere, Collection: &trackCollectionData{ID: other.ID, Name: "Morning", Type: "album"}},
		}, listed)
		require.Equal(t, []collectionTrackData{kept}, f.members(other.ID))
		// A detached Track joins another Collection without a move.
		f.add(other.ID, first)
	})
	t.Run("KeepsPlaylistMemberships", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album, track, solo := f.collection("Night Drive"), f.track("Opening"), f.track("Solo")
		f.add(album.ID, track)
		paths := []string{}
		for _, name := range []string{"Mix", "Focus"} {
			playlist := testkit.DecodeSuccess[trackMembershipData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": name}, http.StatusCreated))
			path := "/api/v1/playlists/" + playlist.ID
			for _, id := range []string{track, solo} {
				testkit.Request(t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": id}, http.StatusCreated)
			}
			paths = append(paths, path)
		}
		// Act
		deleteCollection(t, f.api, album.ID)
		// Assert
		for _, path := range paths {
			detail := testkit.DecodeSuccess[struct {
				Tracks []trackMembershipData `json:"tracks"`
			}](t, testkit.Request(t, f.api, http.MethodGet, path, nil, http.StatusOK))
			require.Equal(t, []trackMembershipData{{ID: track}, {ID: solo}}, detail.Tracks)
		}
	})
	t.Run("ReturnsNotFoundWhenCollectionDoesNotExist", func(t *testing.T) {
		// Arrange
		_, api := newCollectionAPI(t)
		// Act
		missing := testkit.DecodeFailure(t, testkit.Request(t, api, http.MethodDelete, collectionsPath+"/missing", nil, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", missing.Code)
	})
}
