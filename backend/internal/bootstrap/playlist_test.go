package bootstrap_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

type playlistTrackData struct {
	ID              string               `json:"id"`
	CoverURL        *string              `json:"cover_url"`
	DisplayCoverURL *string              `json:"display_cover_url"`
	Collection      *trackCollectionData `json:"collection"`
}

type playlistDetailData struct {
	Tracks []playlistTrackData `json:"tracks"`
}

func TestGetPlaylist(t *testing.T) {
	t.Run("IncludesCollectionAndCoverFallbackInPlaylistOrder", func(t *testing.T) {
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
		got := testkit.DecodeSuccess[playlistDetailData](t, testkit.Request(t, f.api, http.MethodGet, playlist, nil, http.StatusOK))

		// Assert
		require.Equal(t, []playlistTrackData{
			{ID: single},
			{ID: episode, DisplayCoverURL: showCover, Collection: &trackCollectionData{ID: show.ID, Name: "Weekly Talk", Type: "album"}},
			{ID: song, DisplayCoverURL: albumCover, Collection: &trackCollectionData{ID: album.ID, Name: "Night Drive", Type: "album"}},
		}, got.Tracks)
	})
	t.Run("ReturnsNotFoundWhenPlaylistIsMissing", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/playlists/missing", nil, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})
	t.Run("KeepsRemainingTracksWhenATrackIsDeleted", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		kept, removed := f.track("Kept"), f.track("Removed")
		playlist := f.playlist(kept)
		testkit.Request(t, f.api, http.MethodPost, playlist+"/tracks", map[string]any{"track_id": removed}, http.StatusCreated)
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/tracks/"+removed, nil, http.StatusNoContent)
		// Act
		got := testkit.DecodeSuccess[playlistDetailData](t, testkit.Request(t, f.api, http.MethodGet, playlist, nil, http.StatusOK))
		// Assert
		require.Equal(t, []playlistTrackData{{ID: kept}}, got.Tracks)
	})
}

func TestAddPlaylistTrack(t *testing.T) {
	t.Run("RejectsMissingTrack", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		created := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists/"+created.ID+"/tracks", map[string]any{"track_id": "missing"}, http.StatusNotFound))
		// Assert
		require.Equal(t, "NOT_FOUND", failure.Code)
	})
	t.Run("RejectsTrackThatIsNotReady", func(t *testing.T) {
		// Arrange
		f := newMembershipFixture(t)
		created := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
		draft := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Draft", "artist": "Artist"}, http.StatusCreated))
		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists/"+created.ID+"/tracks", map[string]any{"track_id": draft.ID}, http.StatusConflict))
		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})
}

func TestPlaylistFlow(t *testing.T) {
	app := newTestApp(t, "test-secret")
	defer app.Close()
	for _, id := range []string{"a", "b"} {
		_, err := app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,?,?,?,?,?,?,?)`, id, "track-audio", id, id, "[]", 100, 1, 1)
		require.NoError(t, err)
		_, err = app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,?,?,?,?,?,?,?)`, id, id, "artist", id, 10, "ready", 1, 1, id)
		require.NoError(t, err)
	}
	_, err := app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES('draft','draft','artist','draft',0,'draft',1,1)`)
	require.NoError(t, err)
	request := func(method, path, body string, auth bool) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if auth {
			req.Header.Set("Authorization", "Bearer test-secret")
		}
		rec := httptest.NewRecorder()
		app.Router.ServeHTTP(rec, req)
		return rec
	}
	require.Equal(t, http.StatusUnauthorized, request("GET", "/api/v1/playlists", "", false).Code)
	create := func() string {
		t.Helper()
		rec := request("POST", "/api/v1/playlists", `{"name":"Mix"}`, true)
		require.Equal(t, 201, rec.Code, rec.Body.String())
		var result struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
		return "/api/v1/playlists/" + result.Data.ID
	}
	first, second := create(), create()
	require.Equal(t, 200, request("PATCH", first, `{"description":"hello"}`, true).Code)
	require.Equal(t, 200, request("PATCH", first, `{"description":null}`, true).Code)
	require.Equal(t, 400, request("PATCH", first, `{"description":1}`, true).Code)
	require.Equal(t, 400, request("PATCH", first, `{"name":" "}`, true).Code)
	add := func(path, id string) int { return request("POST", path+"/tracks", `{"track_id":"`+id+`"}`, true).Code }
	require.Equal(t, 409, add(first, "draft"))
	require.Equal(t, 404, add(first, "missing"))
	require.Equal(t, 201, add(first, "a"))
	require.Equal(t, 409, add(first, "a"))
	require.Equal(t, 201, add(second, "a"))
	require.Equal(t, 201, add(first, "b"))
	require.Equal(t, 409, request("PUT", first+"/track-order", `{"track_ids":["a","a"]}`, true).Code)
	require.Equal(t, 200, request("PUT", first+"/track-order", `{"track_ids":["b","a"]}`, true).Code)
	rec := request("GET", first, "", true)
	require.Equal(t, 200, rec.Code, rec.Body.String())
	var result struct {
		Data struct {
			Tracks []struct {
				ID string `json:"id"`
			} `json:"tracks"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &result))
	require.Len(t, result.Data.Tracks, 2)
	require.Equal(t, "b", result.Data.Tracks[0].ID)
	require.Equal(t, 200, request("DELETE", first+"/tracks/a", "", true).Code)
	require.Equal(t, 404, request("DELETE", first+"/tracks/a", "", true).Code)
	require.Equal(t, 204, request("DELETE", second, "", true).Code)
	var count int
	require.NoError(t, app.Pool.QueryRow(`SELECT count(*) FROM tracks WHERE id='a'`).Scan(&count))
	require.Equal(t, 1, count)
}
