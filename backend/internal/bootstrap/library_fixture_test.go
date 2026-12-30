package bootstrap_test

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const collectionsPath = "/api/v1/collections"

type collectionData struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Type        string  `json:"type"`
	CoverURL    *string `json:"cover_url"`
}

type collectionTrackData struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	Artist          string    `json:"artist"`
	CoverURL        *string   `json:"cover_url"`
	DurationSeconds int       `json:"duration_seconds"`
	State           string    `json:"state"`
	Position        int       `json:"position"`
	AddedAt         time.Time `json:"added_at"`
}

type trackCollectionData struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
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

// newCollectionAPI returns the assembled app and an authenticated handler for it.
func newCollectionAPI(t *testing.T) (*bootstrap.App, http.Handler) {
	t.Helper()
	app := newTestApp(t, "test-secret")
	t.Cleanup(app.Close)
	return app, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer test-secret")
		app.Router.ServeHTTP(w, r)
	})
}

func createCollection(t *testing.T, api http.Handler, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusCreated))
}

func collectionPath(id string) string { return collectionsPath + "/" + id }

func confirmPath(ownerPath, fileID string) string {
	return ownerPath + "/cover/uploads/" + fileID + "/confirm"
}

// membershipFixture is an assembled app with helpers for Collection membership.
type membershipFixture struct {
	t   *testing.T
	app *bootstrap.App
	api http.Handler
}

func newMembershipFixture(t *testing.T) membershipFixture {
	t.Helper()
	app, api := newCollectionAPI(t)
	return membershipFixture{t: t, app: app, api: api}
}

func (f membershipFixture) collection(name string) collectionData {
	f.t.Helper()
	return createCollection(f.t, f.api, map[string]any{"name": name, "type": "album"})
}

func (f membershipFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	_, err := f.app.Pool.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	require.NoError(f.t, err)
	_, err = f.app.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	require.NoError(f.t, err)
	return id
}

func membersPath(collectionID string) string { return collectionsPath + "/" + collectionID + "/tracks" }

func (f membershipFixture) add(collectionID, trackID string) collectionTrackData {
	f.t.Helper()
	return testkit.DecodeSuccess[collectionTrackData](f.t, testkit.Request(f.t, f.api, http.MethodPost, membersPath(collectionID), map[string]any{"track_id": trackID}, http.StatusCreated))
}

func (f membershipFixture) media(method, url string, body []byte) int {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w.Code
}

func (f membershipFixture) uploadCover(ownerPath, encoded string) string {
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

func (f membershipFixture) setCover(ownerPath string) *string {
	f.t.Helper()
	fileID := f.uploadCover(ownerPath, coverWebP)
	testkit.Request(f.t, f.api, http.MethodPost, confirmPath(ownerPath, fileID), nil, http.StatusOK)
	return f.owner(ownerPath).CoverURL
}

func (f membershipFixture) playlist(trackID string) string {
	f.t.Helper()
	created := testkit.DecodeSuccess[trackCoverData](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
	path := "/api/v1/playlists/" + created.ID
	testkit.Request(f.t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
	return path
}

func (f membershipFixture) owner(path string) ownerCoverData {
	f.t.Helper()
	return testkit.DecodeSuccess[ownerCoverData](f.t, testkit.Request(f.t, f.api, http.MethodGet, path, nil, http.StatusOK))
}
