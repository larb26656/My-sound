package bootstrap_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

func TestTrackRoutesRequireAuthentication(t *testing.T) {
	// Arrange
	app := newTestApp(t, "test-secret")
	defer app.Close()

	// Act
	response := httptest.NewRecorder()
	app.Router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil))

	// Assert
	require.Equal(t, http.StatusUnauthorized, response.Code)

	// Act
	authorized := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil)
	request.Header.Set("Authorization", "Bearer test-secret")
	app.Router.ServeHTTP(authorized, request)

	// Assert
	require.Equal(t, http.StatusNotFound, authorized.Code)
}

type trackListPage struct {
	Data []trackMembershipData `json:"data"`
	Meta struct {
		NextCursor string `json:"nextCursor"`
		PageSize   int    `json:"pageSize"`
	} `json:"meta"`
}

func TestListTracks(t *testing.T) {
	t.Run("PaginatesNewestFirstAndKeepsCollection", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		older, member, newest := f.track("Older"), f.track("Member"), f.track("Newest")
		f.exec(`UPDATE tracks SET created_at = 1 WHERE id = ?`, older)
		f.exec(`UPDATE tracks SET created_at = 2 WHERE id = ?`, member)
		f.exec(`UPDATE tracks SET created_at = 3 WHERE id = ?`, newest)
		f.add(album.ID, member)
		wantMember := &trackCollectionData{ID: album.ID, Name: "Night Drive", Type: "album"}
		// Act
		first := testkit.Decode[trackListPage](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks?pageSize=1", nil, http.StatusOK))
		second := testkit.Decode[trackListPage](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks?pageSize=1&cursor="+first.Meta.NextCursor, nil, http.StatusOK))
		third := testkit.Decode[trackListPage](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks?pageSize=1&cursor="+second.Meta.NextCursor, nil, http.StatusOK))
		// Assert
		require.Equal(t, []trackMembershipData{{ID: newest}}, first.Data)
		require.NotEmpty(t, first.Meta.NextCursor)
		require.Equal(t, []trackMembershipData{{ID: member, Collection: wantMember}}, second.Data)
		require.NotEmpty(t, second.Meta.NextCursor)
		require.Equal(t, []trackMembershipData{{ID: older}}, third.Data)
		require.Empty(t, third.Meta.NextCursor)
	})
	t.Run("BreaksCreationTimeTiesByTrackID", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		album := f.collection("Night Drive")
		later, earlier := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
		f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, later, later, later)
		f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, earlier, earlier, earlier)
		f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',5,5,?)`, later, "Later", later, later)
		f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',5,5,?)`, earlier, "Earlier", earlier, earlier)
		f.add(album.ID, later)
		want := &trackCollectionData{ID: album.ID, Name: "Night Drive", Type: "album"}
		// Act
		listed := testkit.DecodeSuccess[[]trackMembershipData](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
		// Assert
		require.Equal(t, []trackMembershipData{{ID: earlier}, {ID: later, Collection: want}}, listed)
	})
}
