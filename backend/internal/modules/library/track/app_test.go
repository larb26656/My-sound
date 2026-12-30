package track

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const (
	coverWebP     = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="
	nonSquareWebP = "UklGRhwAAABXRUJQVlA4TBAAAAAvA0AAAAdQv6hf/wMR0f8A"
)

type trackAppFixture struct {
	t   *testing.T
	app *apptest.App
	api http.Handler
}

func withBearer(app *apptest.App, token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+token)
		app.Router.ServeHTTP(w, r)
	})
}

func newTrackApp(t *testing.T) trackAppFixture {
	t.Helper()
	app := apptest.NewApp(t)
	return trackAppFixture{t: t, app: app, api: withBearer(app, app.Config.APIKey)}
}

func trackPath(id string) string { return "/api/v1/tracks/" + id }

func confirmPath(ownerPath, fileID string) string {
	return ownerPath + "/cover/uploads/" + fileID + "/confirm"
}

func (f trackAppFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.app.Pool.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f trackAppFixture) stored(query string, args ...any) string {
	f.t.Helper()
	var value string
	require.NoError(f.t, f.app.Pool.QueryRow(query, args...).Scan(&value))
	return value
}

func (f trackAppFixture) collection(name string) string {
	f.t.Helper()
	created := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/collections", map[string]any{"name": name, "type": "album"}, http.StatusCreated))
	return created.ID
}

func (f trackAppFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	return id
}

func (f trackAppFixture) add(collectionID, trackID string) {
	f.t.Helper()
	testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/collections/"+collectionID+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
}

func (f trackAppFixture) media(method, url string, body []byte) int {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w.Code
}

func (f trackAppFixture) uploadCover(ownerPath, encoded string) string {
	f.t.Helper()
	content, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(f.t, err)
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, ownerPath+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
	require.Equal(f.t, http.StatusCreated, f.media(http.MethodPut, upload.UploadURL, content))
	return upload.FileID
}

func (f trackAppFixture) setCover(ownerPath string) *string {
	f.t.Helper()
	fileID := f.uploadCover(ownerPath, coverWebP)
	confirmed := testkit.DecodeSuccess[struct {
		CoverURL *string `json:"cover_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, confirmPath(ownerPath, fileID), nil, http.StatusOK))
	return confirmed.CoverURL
}

func (f trackAppFixture) requireServed(url *string) {
	f.t.Helper()
	require.Equal(f.t, http.StatusOK, f.media(http.MethodGet, *url, nil))
}

func (f trackAppFixture) playlist(trackID string) string {
	f.t.Helper()
	created := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
	path := "/api/v1/playlists/" + created.ID
	testkit.Request(f.t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
	return path
}

type trackCoverData struct {
	ID              string  `json:"id"`
	CoverURL        *string `json:"cover_url"`
	DisplayCoverURL *string `json:"display_cover_url"`
}

type ownerCoverData struct {
	CoverURL *string          `json:"cover_url"`
	Tracks   []trackCoverData `json:"tracks"`
}

func (f trackAppFixture) owner(path string) ownerCoverData {
	f.t.Helper()
	return testkit.DecodeSuccess[ownerCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, path, nil, http.StatusOK))
}

func findCover(t *testing.T, tracks []trackCoverData, id string) trackCoverData {
	t.Helper()
	for _, track := range tracks {
		if track.ID == id {
			return track
		}
	}
	require.FailNow(t, "track is missing", id)
	return trackCoverData{}
}

func (f trackAppFixture) requireCovers(want trackCoverData, playlist, collectionID string) {
	f.t.Helper()
	got := testkit.DecodeSuccess[trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, trackPath(want.ID), nil, http.StatusOK))
	require.Equal(f.t, want, got, "track")
	listed := testkit.DecodeSuccess[[]trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
	require.Equal(f.t, want, findCover(f.t, listed, want.ID), "track list")
	require.Equal(f.t, want, findCover(f.t, f.owner(playlist).Tracks, want.ID), "playlist track")
	if collectionID != "" {
		require.Equal(f.t, want, findCover(f.t, f.owner("/api/v1/collections/"+collectionID).Tracks, want.ID), "collection track")
	}
}

func TestTrackRoutesRequireAuthentication(t *testing.T) {
	t.Run("should reject track requests when credentials are missing", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)

		// Act
		unauthorized := httptest.NewRecorder()
		f.app.Router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil))
		authorized := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/tracks/missing", nil)
		request.Header.Set("Authorization", "Bearer "+f.app.Config.APIKey)
		f.app.Router.ServeHTTP(authorized, request)

		// Assert
		require.Equal(t, http.StatusUnauthorized, unauthorized.Code)
		require.Equal(t, http.StatusNotFound, authorized.Code)
	})
}

func TestTrackAudioUpload(t *testing.T) {
	f := newTrackApp(t)
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if authenticated {
			req.Header.Set("Authorization", "Bearer "+f.app.Config.APIKey)
		}
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		f.app.Router.ServeHTTP(rec, req)
		return rec
	}
	create := func() string {
		rec := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist","duration_seconds":42}`), true)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var response struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		return response.Data.ID
	}

	invalidTrack := create()
	invalidStart := request(http.MethodPost, "/api/v1/tracks/"+invalidTrack+"/audio/uploads", []byte(`{"filename":"bad.wav"}`), true)
	require.Equal(t, http.StatusCreated, invalidStart.Code)
	var invalid struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(invalidStart.Body.Bytes(), &invalid))
	require.Equal(t, http.StatusCreated, request(http.MethodPut, invalid.Data.URL, []byte("not audio"), false).Code)
	invalidConfirm := request(http.MethodPost, "/api/v1/tracks/"+invalidTrack+"/audio/uploads/"+invalid.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusBadRequest, invalidConfirm.Code)
	require.Equal(t, "rejected", f.stored(`SELECT state FROM files WHERE id = ?`, invalid.Data.FileID))

	brokenTrack := create()
	brokenStart := request(http.MethodPost, "/api/v1/tracks/"+brokenTrack+"/audio/uploads", []byte(`{"filename":"empty.wav"}`), true)
	require.Equal(t, http.StatusCreated, brokenStart.Code)
	var broken struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(brokenStart.Body.Bytes(), &broken))
	emptyWAV := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	require.Equal(t, http.StatusCreated, request(http.MethodPut, broken.Data.URL, emptyWAV, false).Code)
	brokenConfirm := request(http.MethodPost, "/api/v1/tracks/"+brokenTrack+"/audio/uploads/"+broken.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusBadRequest, brokenConfirm.Code, brokenConfirm.Body.String())
	require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, broken.Data.FileID))
	require.Equal(t, "draft", f.stored(`SELECT state FROM tracks WHERE id = ?`, brokenTrack))

	trackID, otherID := create(), create()
	audioPath := "/api/v1/tracks/" + trackID + "/audio"
	require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, audioPath, nil, false).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, audioPath, nil, true).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/api/v1/tracks/missing/audio", nil, true).Code)
	rec := request(http.MethodPost, "/api/v1/tracks/"+trackID+"/audio/uploads", []byte(`{"filename":"song.wav"}`), true)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var upload struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &upload))
	path := "/api/v1/tracks/" + trackID + "/audio/uploads/" + upload.Data.FileID + "/confirm"
	require.Equal(t, http.StatusConflict, request(http.MethodPost, path, nil, true).Code)
	require.Equal(t, http.StatusBadRequest, request(http.MethodPost, "/api/v1/tracks/"+otherID+"/audio/uploads/"+upload.Data.FileID+"/confirm", nil, true).Code)
	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, wav, false).Code)
	f.exec(`CREATE TRIGGER fail_audio_attachment BEFORE UPDATE ON tracks BEGIN SELECT RAISE(ABORT, 'attachment failed'); END`)
	require.Equal(t, http.StatusInternalServerError, request(http.MethodPost, path, nil, true).Code)
	require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, upload.Data.FileID))
	f.exec(`DROP TRIGGER fail_audio_attachment`)
	for i := 0; i < 2; i++ {
		rec = request(http.MethodPost, path, nil, true)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var track struct {
			Data struct {
				State    string `json:"state"`
				FileID   string `json:"audio_file_id"`
				Duration int    `json:"duration_seconds"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &track))
		require.Equal(t, "ready", track.Data.State)
		require.Equal(t, upload.Data.FileID, track.Data.FileID)
		require.Equal(t, 1, track.Data.Duration)
	}
	rec = request(http.MethodGet, audioPath, nil, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	var audio struct {
		Data struct {
			URL       string    `json:"url"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &audio))
	require.NotEmpty(t, audio.Data.URL)
	require.True(t, audio.Data.ExpiresAt.After(time.Now()))
	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/"+upload.Data.FileID, nil, false).Code)
	rangeRequest := httptest.NewRequest(http.MethodGet, audio.Data.URL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	f.app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
	require.Equal(t, "bytes 0-3/88244", rangeResponse.Header().Get("Content-Range"))
	require.Equal(t, "RIFF", rangeResponse.Body.String())
}

func TestTrackWriteWithFailedMembershipLookup(t *testing.T) {
	breakLookup := func(f trackAppFixture) {
		f.exec(`ALTER TABLE collection_tracks RENAME TO unavailable_collection_tracks`)
	}

	t.Run("should not create a track", func(t *testing.T) {
		f := newTrackApp(t)
		breakLookup(f)
		testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Opening", "artist": "Artist"}, http.StatusInternalServerError)
		require.Equal(t, "0", f.stored(`SELECT COUNT(*) FROM tracks`))
	})

	t.Run("should not edit metadata", func(t *testing.T) {
		f := newTrackApp(t)
		track := f.track("Opening")
		breakLookup(f)
		testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "Changed", "artist": "Artist"}, http.StatusInternalServerError)
		require.Equal(t, "Opening", f.stored(`SELECT title FROM tracks WHERE id = ?`, track))
	})

	t.Run("should not confirm a cover", func(t *testing.T) {
		f := newTrackApp(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), coverWebP)
		breakLookup(f)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusInternalServerError)
		require.Equal(t, "", f.stored(`SELECT COALESCE(cover_file_id, '') FROM tracks WHERE id = ?`, track))
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})

	t.Run("should still record a rejected cover", func(t *testing.T) {
		f := newTrackApp(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), nonSquareWebP)
		breakLookup(f)
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest))
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, "rejected", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})
}

func TestTrackDisplayCover(t *testing.T) {
	t.Run("should be null when neither the track nor the collection has a cover", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.setCover(playlist)
		f.add(album, track)
		got := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodGet, trackPath(track), nil, http.StatusOK))
		require.Contains(t, got, "display_cover_url")
		require.Nil(t, got["display_cover_url"])
		f.requireCovers(trackCoverData{ID: track}, playlist, album)
	})

	t.Run("should fall back to the collection cover", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		cover := f.setCover("/api/v1/collections/" + album)
		want := trackCoverData{ID: track, DisplayCoverURL: cover}
		added := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/collections/"+album+"/tracks", map[string]any{"track_id": track}, http.StatusCreated))
		require.Equal(t, want, added)
		f.requireCovers(want, playlist, album)
		edited := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "New", "artist": "Artist"}, http.StatusOK))
		require.Equal(t, want, edited)
		reordered := testkit.DecodeSuccess[ownerCoverData](t, testkit.Request(t, f.api, http.MethodPut, "/api/v1/collections/"+album+"/track-order", map[string]any{"track_ids": []string{track}}, http.StatusOK))
		require.Equal(t, ownerCoverData{CoverURL: cover, Tracks: []trackCoverData{want}}, reordered)
	})

	t.Run("should prefer the track cover until it is removed", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		fallback := f.setCover("/api/v1/collections/" + album)
		f.add(album, track)
		fileID := f.uploadCover(trackPath(track), coverWebP)
		confirmed := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusOK))
		own := confirmed.CoverURL
		want := trackCoverData{ID: track, CoverURL: own, DisplayCoverURL: own}
		require.Equal(t, want, confirmed)
		f.requireCovers(want, playlist, album)
		f.requireServed(fallback)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track)+"/cover", nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: fallback}, playlist, album)
	})

	t.Run("should follow collection cover changes", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.add(album, track)
		for range 2 {
			cover := f.setCover("/api/v1/collections/" + album)
			f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: cover}, playlist, album)
		}
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+album+"/cover", nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track}, playlist, album)
	})

	t.Run("should follow membership changes and keep collection files", func(t *testing.T) {
		f := newTrackApp(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		playlist := f.playlist(track)
		fromCover, toCover := f.setCover("/api/v1/collections/"+from), f.setCover("/api/v1/collections/"+to)
		f.add(from, track)
		moved := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/collections/"+to+"/tracks", map[string]any{"track_id": track, "move_from_collection_id": from}, http.StatusCreated))
		want := trackCoverData{ID: track, DisplayCoverURL: toCover}
		require.Equal(t, want, moved)
		f.requireCovers(want, playlist, to)
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+to+"/tracks/"+track, nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track}, playlist, "")
		f.requireServed(fromCover)
		f.requireServed(toCover)
	})

	t.Run("should clear the fallback and keep the track cover when the collection is deleted", func(t *testing.T) {
		f := newTrackApp(t)
		album, plain, covered := f.collection("Night Drive"), f.track("Plain"), f.track("Covered")
		plainList, coveredList := f.playlist(plain), f.playlist(covered)
		f.setCover("/api/v1/collections/" + album)
		own := f.setCover(trackPath(covered))
		f.add(album, plain)
		f.add(album, covered)
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+album, nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: plain}, plainList, "")
		f.requireCovers(trackCoverData{ID: covered, CoverURL: own, DisplayCoverURL: own}, coveredList, "")
		f.requireServed(own)
	})

	t.Run("should never claim the collection file when the track cover changes", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		fileID := f.uploadCover("/api/v1/collections/"+album, coverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath("/api/v1/collections/"+album, fileID), nil, http.StatusOK)
		f.add(album, track)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track)+"/cover", nil, http.StatusNoContent)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track), nil, http.StatusNoContent)
		cover := testkit.DecodeSuccess[struct {
			CoverURL *string `json:"cover_url"`
		}](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/collections/"+album, nil, http.StatusOK)).CoverURL
		require.NotNil(t, cover)
		f.requireServed(cover)
	})

	t.Run("should leave the playlist cover independent", func(t *testing.T) {
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		bare, decorated := f.playlist(track), f.playlist(track)
		playlistCover := f.setCover(decorated)
		cover := f.setCover("/api/v1/collections/" + album)
		f.add(album, track)
		want := []trackCoverData{{ID: track, DisplayCoverURL: cover}}
		require.Equal(t, ownerCoverData{Tracks: want}, f.owner(bare))
		require.Equal(t, ownerCoverData{CoverURL: playlistCover, Tracks: want}, f.owner(decorated))
	})
}
