package collection

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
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

type collectionAppFixture struct {
	t   *testing.T
	app *apptest.App
	api http.Handler
}

func newCollectionApp(t *testing.T) collectionAppFixture {
	t.Helper()
	app := apptest.NewApp(t)
	return collectionAppFixture{t: t, app: app, api: apptest.WithBearer(app, app.Config.APIKey)}
}

func createCollection(t *testing.T, api http.Handler, body map[string]any) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodPost, collectionsPath, body, http.StatusCreated))
}

func getCollection(t *testing.T, api http.Handler, id string) collectionData {
	t.Helper()
	return testkit.DecodeSuccess[collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath+"/"+id, nil, http.StatusOK))
}

func listCollections(t *testing.T, api http.Handler) []collectionData {
	t.Helper()
	return testkit.DecodeSuccess[[]collectionData](t, testkit.Request(t, api, http.MethodGet, collectionsPath, nil, http.StatusOK))
}

func collectionPath(id string) string { return collectionsPath + "/" + id }

func confirmPath(ownerPath, fileID string) string {
	return ownerPath + "/cover/uploads/" + fileID + "/confirm"
}

func (f collectionAppFixture) exec(query string, args ...any) {
	f.t.Helper()
	_, err := f.app.Pool.Exec(query, args...)
	require.NoError(f.t, err)
}

func (f collectionAppFixture) collection(name string) collectionData {
	f.t.Helper()
	return createCollection(f.t, f.api, map[string]any{"name": name, "type": "album"})
}

func (f collectionAppFixture) track(title string) string {
	f.t.Helper()
	id := uuid.NewString()
	f.exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,created_at,confirmation_deadline) VALUES(?,'track-audio',?,?,'[]',100,1,1)`, id, id, id)
	f.exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id) VALUES(?,?,'Artist',?,120,'ready',1,1,?)`, id, title, id, id)
	return id
}

func (f collectionAppFixture) add(collectionID, trackID string) {
	f.t.Helper()
	testkit.Request(f.t, f.api, http.MethodPost, collectionPath(collectionID)+"/tracks", map[string]any{"track_id": trackID}, http.StatusCreated)
}

func (f collectionAppFixture) memberIDs(collectionID string) []string {
	f.t.Helper()
	detail := testkit.DecodeSuccess[struct {
		Tracks []struct {
			ID string `json:"id"`
		} `json:"tracks"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodGet, collectionPath(collectionID), nil, http.StatusOK))
	ids := make([]string, 0, len(detail.Tracks))
	for _, member := range detail.Tracks {
		ids = append(ids, member.ID)
	}
	return ids
}

func (f collectionAppFixture) media(method, url string, body []byte) *httptest.ResponseRecorder {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.app.Router.ServeHTTP(w, httptest.NewRequest(method, url, bytes.NewReader(body)))
	return w
}

func (f collectionAppFixture) mediaStatus(method, url string, body []byte) int {
	f.t.Helper()
	return f.media(method, url, body).Code
}

func (f collectionAppFixture) uploadCover(ownerPath, encoded string) string {
	f.t.Helper()
	content, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(f.t, err)
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, ownerPath+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
	require.Equal(f.t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, content))
	return upload.FileID
}

func (f collectionAppFixture) setCover(ownerPath string) *string {
	f.t.Helper()
	fileID := f.uploadCover(ownerPath, testkit.CoverWebP)
	testkit.Request(f.t, f.api, http.MethodPost, confirmPath(ownerPath, fileID), nil, http.StatusOK)
	return testkit.DecodeSuccess[collectionData](f.t, testkit.Request(f.t, f.api, http.MethodGet, ownerPath, nil, http.StatusOK)).CoverURL
}

func (f collectionAppFixture) requireServed(url *string) {
	f.t.Helper()
	require.Equal(f.t, http.StatusOK, f.mediaStatus(http.MethodGet, *url, nil))
}

func (f collectionAppFixture) issuedCover(id string) string {
	f.t.Helper()
	cover := getCollection(f.t, f.api, id).CoverURL
	require.NotNil(f.t, cover)
	return *cover
}

func TestCollectionRoutesRequireAuthentication(t *testing.T) {
	t.Run("should reject collection requests when credentials are missing", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		created := f.collection("Night Drive")

		// Act & Assert
		testkit.Request(t, f.app.Router, http.MethodGet, collectionsPath, nil, http.StatusUnauthorized)
		testkit.Request(t, f.app.Router, http.MethodPost, collectionsPath, map[string]any{"name": "Other", "type": "album"}, http.StatusUnauthorized)
		testkit.Request(t, f.app.Router, http.MethodPatch, collectionPath(created.ID), map[string]any{"name": "Edited"}, http.StatusUnauthorized)
		testkit.Request(t, f.app.Router, http.MethodDelete, collectionPath(created.ID), nil, http.StatusUnauthorized)
		require.Equal(t, []collectionData{created}, listCollections(t, f.api))
	})
}

func TestCollectionCover(t *testing.T) {
	t.Run("should be null for a new collection", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)

		// Act
		created := testkit.DecodeSuccess[map[string]any](t, testkit.Request(t, f.api, http.MethodPost, collectionsPath, map[string]any{"name": "Night Drive", "type": "album"}, http.StatusCreated))

		// Assert
		require.Contains(t, created, "cover_url")
		require.Nil(t, created["cover_url"])
	})

	t.Run("should report the confirmed cover in responses", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		want := f.collection("Night Drive")
		fileID := f.uploadCover(collectionPath(want.ID), testkit.CoverWebP)

		// Act
		confirmed := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(want.ID), fileID), nil, http.StatusOK))
		want.CoverURL = confirmed.CoverURL

		// Assert
		require.NotNil(t, want.CoverURL)
		require.Equal(t, want, confirmed)
		require.Equal(t, want, getCollection(t, f.api, want.ID))
		require.Equal(t, []collectionData{want}, listCollections(t, f.api))
		f.requireServed(want.CoverURL)
	})

	t.Run("should keep the cover when confirmed again or edited", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Night Drive")
		fileID := f.uploadCover(collectionPath(album.ID), testkit.CoverWebP)
		confirmed := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), fileID), nil, http.StatusOK))
		cover := confirmed.CoverURL

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), fileID), nil, http.StatusOK)
		edited := testkit.DecodeSuccess[collectionData](t, testkit.Request(t, f.api, http.MethodPatch, collectionPath(album.ID), map[string]any{"name": "Morning"}, http.StatusOK))

		// Assert
		require.Equal(t, cover, edited.CoverURL)
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		f.requireServed(edited.CoverURL)
	})

	t.Run("should replace and remove the cover", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Night Drive")
		f.setCover(collectionPath(album.ID))

		// Act & Assert
		replacement := f.setCover(collectionPath(album.ID))
		require.Equal(t, replacement, getCollection(t, f.api, album.ID).CoverURL)
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(album.ID)+"/cover", nil, http.StatusNoContent)
		require.Nil(t, getCollection(t, f.api, album.ID).CoverURL)
	})

	t.Run("should reject a non-square image and keep the cover", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Night Drive")
		cover := f.setCover(collectionPath(album.ID))
		invalid := f.uploadCover(collectionPath(album.ID), testkit.NonSquareWebP)

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), invalid), nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		var state string
		require.NoError(t, f.app.Pool.QueryRow(`SELECT state FROM files WHERE id = ?`, invalid).Scan(&state))
		require.Equal(t, "rejected", state)
	})

	t.Run("should return conflict when the file is not uploaded", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		path := collectionPath(f.collection("Night Drive").ID)
		upload := testkit.DecodeSuccess[struct {
			FileID string `json:"file_id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, path+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(path, upload.FileID), nil, http.StatusConflict))

		// Assert
		require.Equal(t, "CONFLICT", failure.Code)
	})

	t.Run("should reject a file issued for another owner", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album, other, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		for _, owner := range []string{collectionPath(other.ID), "/api/v1/tracks/" + track} {
			foreign := f.uploadCover(owner, testkit.CoverWebP)

			// Act
			failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(collectionPath(album.ID), foreign), nil, http.StatusBadRequest))

			// Assert
			require.Equal(t, "VALIDATION", failure.Code)
		}
		require.Nil(t, getCollection(t, f.api, album.ID).CoverURL)
	})

	t.Run("should keep the collection and cover when deletion fails", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album, track := f.collection("Night Drive"), f.track("Opening")
		f.add(album.ID, track)
		cover := f.setCover(collectionPath(album.ID))
		f.exec(`CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(album.ID), nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, cover, getCollection(t, f.api, album.ID).CoverURL)
		require.Equal(t, []string{track}, f.memberIDs(album.ID))
		f.requireServed(cover)
	})

	t.Run("should return not found when the collection does not exist", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		missing := collectionPath("missing")

		// Act & Assert
		testkit.Request(t, f.api, http.MethodPost, missing+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusNotFound)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(missing, "file"), nil, http.StatusNotFound)
		testkit.Request(t, f.api, http.MethodDelete, missing+"/cover", nil, http.StatusNotFound)
	})
}

func TestCollectionCoverLifecycle(t *testing.T) {
	t.Run("should serve a confirmed cover from its public URL and File ID", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		fileID := f.uploadCover(base, testkit.CoverWebP)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(album.ID)
		served := f.media(http.MethodGet, coverURL, nil)

		// Assert
		require.Equal(t, http.StatusOK, served.Code)
		require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})

	t.Run("should keep the previous cover when replacing it fails", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		first := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, first), nil, http.StatusOK)
		firstURL := f.issuedCover(album.ID)
		second := f.uploadCover(base, testkit.CoverWebP)
		f.exec(`CREATE TRIGGER reject_cover BEFORE UPDATE ON files WHEN NEW.state = 'deleted' BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, second), nil, http.StatusInternalServerError)

		// Assert
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, firstURL, nil))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, "/media/"+first, nil))
		var state string
		require.NoError(t, f.app.Pool.QueryRow(`SELECT state FROM files WHERE id = ?`, second).Scan(&state))
		require.Equal(t, "pending", state)
	})

	t.Run("should retire the previous cover after a successful replacement", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		first := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, first), nil, http.StatusOK)
		firstURL := f.issuedCover(album.ID)
		second := f.uploadCover(base, testkit.CoverWebP)

		// Act
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, second), nil, http.StatusOK)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, firstURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+first, nil))
		require.Equal(t, http.StatusOK, f.mediaStatus(http.MethodGet, f.issuedCover(album.ID), nil))
	})

	t.Run("should stop serving the cover after it is removed", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		fileID := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(album.ID)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, base+"/cover", nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, coverURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})

	t.Run("should reject an invalid cover image", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		upload := testkit.DecodeSuccess[struct {
			FileID    string `json:"file_id"`
			UploadURL string `json:"upload_url"`
		}](t, testkit.Request(t, f.api, http.MethodPost, base+"/cover/uploads", map[string]any{"filename": "cover.webp"}, http.StatusCreated))
		require.Equal(t, http.StatusCreated, f.mediaStatus(http.MethodPut, upload.UploadURL, []byte("bad")))

		// Act
		failure := testkit.DecodeFailure(t, testkit.Request(t, f.api, http.MethodPost, confirmPath(base, upload.FileID), nil, http.StatusBadRequest))

		// Assert
		require.Equal(t, "VALIDATION", failure.Code)
	})

	t.Run("should stop serving the cover after the collection is deleted", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album := f.collection("Album")
		base := collectionPath(album.ID)
		fileID := f.uploadCover(base, testkit.CoverWebP)
		testkit.Request(t, f.api, http.MethodPost, confirmPath(base, fileID), nil, http.StatusOK)
		coverURL := f.issuedCover(album.ID)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, base, nil, http.StatusNoContent)

		// Assert
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, coverURL, nil))
		require.Equal(t, http.StatusNotFound, f.mediaStatus(http.MethodGet, "/media/"+fileID, nil))
	})
}

func TestCollectionMembershipAndPlaylists(t *testing.T) {
	t.Run("should keep playlist membership when collection membership changes", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		from, to, track := f.collection("Night Drive"), f.collection("Morning"), f.track("Opening")
		playlist := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": "Mix"}, http.StatusCreated))
		path := "/api/v1/playlists/" + playlist.ID
		testkit.Request(t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": track}, http.StatusCreated)
		inPlaylist := func() {
			t.Helper()
			detail := testkit.DecodeSuccess[struct {
				Tracks []struct {
					ID string `json:"id"`
				} `json:"tracks"`
			}](t, testkit.Request(t, f.api, http.MethodGet, path, nil, http.StatusOK))
			require.Len(t, detail.Tracks, 1)
			require.Equal(t, track, detail.Tracks[0].ID)
		}

		// Act & Assert
		f.add(from.ID, track)
		inPlaylist()
		testkit.Request(t, f.api, http.MethodPost, collectionPath(to.ID)+"/tracks", map[string]any{"track_id": track, "move_from_collection_id": from.ID}, http.StatusCreated)
		inPlaylist()
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(to.ID)+"/tracks/"+track, nil, http.StatusNoContent)
		inPlaylist()
	})
}

func TestDeleteCollectionDetachesTracks(t *testing.T) {
	t.Run("should detach tracks and keep them in the library", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album, other := f.collection("Night Drive"), f.collection("Morning")
		first, second, elsewhere := f.track("Opening"), f.track("Closing"), f.track("Elsewhere")
		f.add(album.ID, first)
		f.add(album.ID, second)
		f.add(other.ID, elsewhere)

		// Act
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(album.ID), nil, http.StatusNoContent)

		// Assert
		listed := testkit.DecodeSuccess[[]struct {
			ID         string `json:"id"`
			Collection *struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Type string `json:"type"`
			} `json:"collection"`
		}](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))
		require.ElementsMatch(t, []string{first, second, elsewhere}, []string{listed[0].ID, listed[1].ID, listed[2].ID})
		for _, track := range listed {
			if track.ID == elsewhere {
				require.NotNil(t, track.Collection)
				require.Equal(t, other.ID, track.Collection.ID)
				continue
			}
			require.Nil(t, track.Collection)
		}
		require.Equal(t, []string{elsewhere}, f.memberIDs(other.ID))
		f.add(other.ID, first)
	})
}

func TestDeleteCollectionKeepsPlaylistMemberships(t *testing.T) {
	t.Run("should keep playlist memberships when the collection is deleted", func(t *testing.T) {
		// Arrange
		f := newCollectionApp(t)
		album, track, solo := f.collection("Night Drive"), f.track("Opening"), f.track("Solo")
		f.add(album.ID, track)
		paths := []string{}
		for _, name := range []string{"Mix", "Focus"} {
			playlist := testkit.DecodeSuccess[struct {
				ID string `json:"id"`
			}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/playlists", map[string]any{"name": name}, http.StatusCreated))
			path := "/api/v1/playlists/" + playlist.ID
			for _, id := range []string{track, solo} {
				testkit.Request(t, f.api, http.MethodPost, path+"/tracks", map[string]any{"track_id": id}, http.StatusCreated)
			}
			paths = append(paths, path)
		}

		// Act
		testkit.Request(t, f.api, http.MethodDelete, collectionPath(album.ID), nil, http.StatusNoContent)

		// Assert
		for _, path := range paths {
			detail := testkit.DecodeSuccess[struct {
				Tracks []struct {
					ID string `json:"id"`
				} `json:"tracks"`
			}](t, testkit.Request(t, f.api, http.MethodGet, path, nil, http.StatusOK))
			require.Equal(t, []string{track, solo}, []string{detail.Tracks[0].ID, detail.Tracks[1].ID})
		}
	})
}
