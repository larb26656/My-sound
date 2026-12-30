package track

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

type trackAppFixture struct {
	t   *testing.T
	app *apptest.App
	api http.Handler
}

func newTrackApp(t *testing.T) trackAppFixture {
	t.Helper()
	app := apptest.NewApp(t)
	return trackAppFixture{t: t, app: app, api: apptest.WithBearer(app, app.Config.APIKey)}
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

func (f trackAppFixture) createDraft(title string) string {
	f.t.Helper()
	created := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": title, "artist": "Artist", "duration_seconds": 42}, http.StatusCreated))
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

func (f trackAppFixture) media(method, url string, body []byte) *httptest.ResponseRecorder {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w
}

func (f trackAppFixture) mediaStatus(method, url string, body []byte) int {
	f.t.Helper()
	return f.media(method, url, body).Code
}

type uploadData struct {
	FileID    string `json:"file_id"`
	UploadURL string `json:"upload_url"`
}

func (f trackAppFixture) startCover(ownerPath string) uploadData {
	f.t.Helper()
	return testkit.DecodeSuccess[uploadData](f.t, testkit.Request(f.t, f.api, http.MethodPost, ownerPath+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
}

func (f trackAppFixture) uploadCover(ownerPath, encoded string) string {
	f.t.Helper()
	content := []byte(encoded)
	if encoded == testkit.CoverWebP || encoded == testkit.NonSquareWebP {
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		require.NoError(f.t, err)
		content = decoded
	}
	upload := f.startCover(ownerPath)
	require.Equal(f.t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, content))
	return upload.FileID
}

func (f trackAppFixture) setCover(ownerPath string) *string {
	f.t.Helper()
	fileID := f.uploadCover(ownerPath, testkit.CoverWebP)
	confirmed := testkit.DecodeSuccess[struct {
		CoverURL *string `json:"cover_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, confirmPath(ownerPath, fileID), nil, http.StatusOK))
	return confirmed.CoverURL
}

func (f trackAppFixture) requireServed(url *string) {
	f.t.Helper()
	require.Equal(f.t, http.StatusOK, f.mediaStatus(http.MethodGet, *url, nil))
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

func (f trackAppFixture) issuedCover(path string) string {
	f.t.Helper()
	got := f.owner(path)
	require.NotNil(f.t, got.CoverURL)
	return *got.CoverURL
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

func (f trackAppFixture) startAudio(trackID, filename string) uploadData {
	f.t.Helper()
	return testkit.DecodeSuccess[uploadData](f.t, testkit.Request(f.t, f.api, http.MethodPost, trackPath(trackID)+"/audio/uploads", map[string]any{"filename": filename}, http.StatusCreated))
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

func TestTrackCoverLifecycle(t *testing.T) {
	t.Run("should serve a confirmed cover from its public URL and File ID", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		fileID := f.uploadCover(base, testkit.CoverWebP)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(base)
		served := f.media(http.MethodGet, coverURL, nil)

		// Assert
		require.Equal(t, http.StatusOK, served.Code)
		require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})

	t.Run("should keep the previous cover when replacing it fails", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		first := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, first), nil, http.StatusOK)
		firstURL := f.issuedCover(base)
		second := f.uploadCover(base, testkit.CoverWebP)
		f.exec(`CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, second), nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, firstURL, nil))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, "/media/"+first, nil))
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, second))
	})

	t.Run("should retire the previous cover after a successful replacement", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		first := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, first), nil, http.StatusOK)
		firstURL := f.issuedCover(base)
		second := f.uploadCover(base, testkit.CoverWebP)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, second), nil, http.StatusOK)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, firstURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+first, nil))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, f.issuedCover(base), nil))
	})

	t.Run("should stop serving the cover after it is removed", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		fileID := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(base)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, coverURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})

	t.Run("should reject an invalid cover image", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		invalid := f.uploadCover(base, "bad")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(base, invalid), nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should stop serving the cover after the track is deleted", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		base := trackPath(track)
		fileID := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(base)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, base, nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, coverURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})
}

func TestRejectInvalidTrackAudio(t *testing.T) {
	t.Run("should reject bytes that are not audio", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "bad.wav")
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, []byte("not audio")))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, trackPath(track)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, "rejected", f.stored(`SELECT state FROM files WHERE id = ?`, upload.FileID))
	})

	t.Run("should keep a draft track when the WAV has no samples", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "empty.wav")
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, testkit.EmptyWAV()))

		// Act
		testkit.Request(t, f.api, http.MethodPost, trackPath(track)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusBadRequest)

		// Assert
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, upload.FileID))
		require.Equal(t, "draft", f.stored(`SELECT state FROM tracks WHERE id = ?`, track))
	})
}

func TestTrackAudioAccess(t *testing.T) {
	t.Run("should require authentication and report missing audio", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		audioPath := trackPath(track) + "/audio"

		// Act
		unauthorized := testkit.DecodeFailure(t, testkit.Request(t, f.app.Router, http.MethodGet, audioPath, nil, http.StatusUnauthorized))
		missingAudio := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodGet, audioPath, nil, http.StatusNotFound))
		missingTrack := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks/missing/audio", nil, http.StatusNotFound))

		// Assert
		require.Equal(t, "UNAUTHORIZED", unauthorized.Code)
		require.Equal(t, "NOT_FOUND", missingAudio.Code)
		require.Equal(t, "NOT_FOUND", missingTrack.Code)
	})
}

func TestConfirmTrackAudioUpload(t *testing.T) {
	t.Run("should reject confirmation before the file is uploaded", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "song.wav")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, trackPath(track)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusConflict))

		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})

	t.Run("should reject a file issued for another track", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track, other := f.createDraft("Song"), f.createDraft("Other")
		upload := f.startAudio(track, "song.wav")

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, trackPath(other)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should keep the upload pending when attaching audio fails", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "song.wav")
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, testkit.ValidWAV()))
		f.exec(`CREATE TRIGGER fail_audio_attachment BEFORE UPDATE ON tracks BEGIN SELECT RAISE(ABORT, 'attachment failed'); END`)

		// Act
		testkit.Request(t, f.api, http.MethodPost, trackPath(track)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, upload.FileID))
	})

	t.Run("should mark the track ready and allow confirming again", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "song.wav")
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, testkit.ValidWAV()))
		path := trackPath(track) + "/audio/uploads/" + upload.FileID + "/confirm"

		// Act
		first := testkit.DecodeSuccess[struct {
			State    string `json:"state"`
			FileID   string `json:"audio_file_id"`
			Duration int    `json:"duration_seconds"`
		}](t, testkit.Request(t, f.api, http.MethodPost, path, nil, http.StatusOK))
		second := testkit.DecodeSuccess[struct {
			State    string `json:"state"`
			FileID   string `json:"audio_file_id"`
			Duration int    `json:"duration_seconds"`
		}](t, testkit.Request(t, f.api, http.MethodPost, path, nil, http.StatusOK))

		// Assert
		require.Equal(t, "ready", first.State)
		require.Equal(t, upload.FileID, first.FileID)
		require.Equal(t, 1, first.Duration)
		require.Equal(t, first, second)
	})
}

func TestReadTrackAudio(t *testing.T) {
	t.Run("should issue a temporary URL and serve a byte range", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.createDraft("Song")
		upload := f.startAudio(track, "song.wav")
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, testkit.ValidWAV()))
		testkit.Request(t, f.api, http.MethodPost, trackPath(track)+"/audio/uploads/"+upload.FileID+"/confirm", nil, http.StatusOK)

		// Act
		response := testkit.Request(t, f.api, http.MethodGet, trackPath(track)+"/audio", nil, http.StatusOK)
		audio := testkit.DecodeSuccess[struct {
			URL       string    `json:"url"`
			ExpiresAt time.Time `json:"expires_at"`
		}](t, response)
		rangeRequest := httptest.NewRequest(http.MethodGet, audio.URL, nil)
		rangeRequest.Header.Set("Range", "bytes=0-3")
		rangeResponse := httptest.NewRecorder()
		f.app.Router.ServeHTTP(rangeResponse, rangeRequest)

		// Assert
		require.Equal(t, "no-store", response.Header().Get("Cache-Control"))
		require.NotEmpty(t, audio.URL)
		require.True(t, audio.ExpiresAt.After(time.Now()))
		require.Equal(t, http.StatusForbidden, f.mediaStatus(http.MethodGet, "/media/"+upload.FileID, nil))
		require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
		require.Equal(t, "bytes 0-3/88244", rangeResponse.Header().Get("Content-Range"))
		require.Equal(t, "RIFF", rangeResponse.Body.String())
	})
}

func TestTrackWriteWithFailedMembershipLookup(t *testing.T) {
	breakLookup := func(f trackAppFixture) {
		f.exec(`ALTER TABLE collection_tracks RENAME TO unavailable_collection_tracks`)
	}

	t.Run("should not create a track", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		breakLookup(f)

		// Act
		testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Opening", "artist": "Artist"}, http.StatusInternalServerError)

		// Assert
		require.Equal(t, "0", f.stored(`SELECT COUNT(*) FROM tracks`))
	})

	t.Run("should not edit metadata", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.track("Opening")
		breakLookup(f)

		// Act
		testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "Changed", "artist": "Artist"}, http.StatusInternalServerError)

		// Assert
		require.Equal(t, "Opening", f.stored(`SELECT title FROM tracks WHERE id = ?`, track))
	})

	t.Run("should not confirm a cover", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), testkit.CoverWebP)
		breakLookup(f)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, "", f.stored(`SELECT COALESCE(cover_file_id, '') FROM tracks WHERE id = ?`, track))
		require.Equal(t, "pending", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})

	t.Run("should still record a rejected cover", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		track := f.track("Opening")
		fileID := f.uploadCover(trackPath(track), testkit.NonSquareWebP)
		breakLookup(f)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, "rejected", f.stored(`SELECT state FROM files WHERE id = ?`, fileID))
	})
}

func TestTrackDisplayCover(t *testing.T) {
	t.Run("should be null when neither the track nor the collection has a cover", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.setCover(playlist)
		f.add(album, track)

		// Act
		got := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodGet, trackPath(track), nil, http.StatusOK))

		// Assert
		require.Contains(t, got, "display_cover_url")
		require.Nil(t, got["display_cover_url"])
		f.requireCovers(trackCoverData{ID: track}, playlist, album)
	})

	t.Run("should fall back to the collection cover", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		cover := f.setCover("/api/v1/collections/" + album)
		want := trackCoverData{ID: track, DisplayCoverURL: cover}

		// Act
		added := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/collections/"+album+"/tracks", map[string]any{"track_id": track}, http.StatusCreated))

		// Assert
		require.Equal(t, want, added)
		f.requireCovers(want, playlist, album)
		edited := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPut, trackPath(track)+"/metadata", map[string]any{"title": "New", "artist": "Artist"}, http.StatusOK))
		require.Equal(t, want, edited)
		reordered := testkit.DecodeSuccess[ownerCoverData](t, testkit.Request(t, f.api, http.MethodPut, "/api/v1/collections/"+album+"/track-order", map[string]any{"track_ids": []string{track}}, http.StatusOK))
		require.Equal(t, ownerCoverData{CoverURL: cover, Tracks: []trackCoverData{want}}, reordered)
	})

	t.Run("should prefer the track cover until it is removed", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		fallback := f.setCover("/api/v1/collections/" + album)
		f.add(album, track)
		fileID := f.uploadCover(trackPath(track), testkit.CoverWebP)

		// Act
		confirmed := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusOK))

		// Assert
		own := confirmed.CoverURL
		want := trackCoverData{ID: track, CoverURL: own, DisplayCoverURL: own}
		require.Equal(t, want, confirmed)
		f.requireCovers(want, playlist, album)
		f.requireServed(fallback)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track)+"/cover", nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: fallback}, playlist, album)
	})

	t.Run("should follow collection cover changes", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		playlist := f.playlist(track)
		f.add(album, track)

		// Act
		cover := f.setCover("/api/v1/collections/" + album)

		// Assert
		f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: cover}, playlist, album)
		cover = f.setCover("/api/v1/collections/" + album)
		f.requireCovers(trackCoverData{ID: track, DisplayCoverURL: cover}, playlist, album)
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+album+"/cover", nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track}, playlist, album)
	})

	t.Run("should follow membership changes and keep collection files", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		playlist := f.playlist(track)
		fromCover, toCover := f.setCover("/api/v1/collections/"+from), f.setCover("/api/v1/collections/"+to)
		f.add(from, track)

		// Act
		moved := testkit.DecodeSuccess[trackCoverData](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/collections/"+to+"/tracks", map[string]any{"track_id": track, "move_from_collection_id": from}, http.StatusCreated))

		// Assert
		want := trackCoverData{ID: track, DisplayCoverURL: toCover}
		require.Equal(t, want, moved)
		f.requireCovers(want, playlist, to)
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+to+"/tracks/"+track, nil, http.StatusNoContent)
		f.requireCovers(trackCoverData{ID: track}, playlist, "")
		f.requireServed(fromCover)
		f.requireServed(toCover)
	})

	t.Run("should clear the fallback and keep the track cover when the collection is deleted", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, plain, covered := f.collection("Night Drive"), f.track("Plain"), f.track("Covered")
		plainList, coveredList := f.playlist(plain), f.playlist(covered)
		f.setCover("/api/v1/collections/" + album)
		own := f.setCover(trackPath(covered))
		f.add(album, plain)
		f.add(album, covered)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, "/api/v1/collections/"+album, nil, http.StatusNoContent)

		// Assert
		f.requireCovers(trackCoverData{ID: plain}, plainList, "")
		f.requireCovers(trackCoverData{ID: covered, CoverURL: own, DisplayCoverURL: own}, coveredList, "")
		f.requireServed(own)
	})

	t.Run("should never claim the collection file when the track cover changes", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		fileID := f.uploadCover("/api/v1/collections/"+album, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath("/api/v1/collections/"+album, fileID), nil, http.StatusOK)
		f.add(album, track)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(trackPath(track), fileID), nil, http.StatusBadRequest)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track)+"/cover", nil, http.StatusNoContent)
		testkit.Request(t, f.api, http.MethodDelete, trackPath(track), nil, http.StatusNoContent)

		// Assert
		cover := testkit.DecodeSuccess[struct {
			CoverURL *string `json:"cover_url"`
		}](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/collections/"+album, nil, http.StatusOK)).CoverURL
		require.NotNil(t, cover)
		f.requireServed(cover)
	})

	t.Run("should leave the playlist cover independent", func(t *testing.T) {
		// Arrange
		f := newTrackApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		bare, decorated := f.playlist(track), f.playlist(track)
		playlistCover := f.setCover(decorated)
		cover := f.setCover("/api/v1/collections/" + album)

		// Act
		f.add(album, track)

		// Assert
		want := []trackCoverData{{ID: track, DisplayCoverURL: cover}}
		require.Equal(t, ownerCoverData{Tracks: want}, f.owner(bare))
		require.Equal(t, ownerCoverData{CoverURL: playlistCover, Tracks: want}, f.owner(decorated))
	})
}
