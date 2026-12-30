package file

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

type fileAppFixture struct {
	t   *testing.T
	app *apptest.App
	api http.Handler
}

func newFileApp(t *testing.T, configure ...func(*bootstrap.Config)) fileAppFixture {
	t.Helper()
	app := apptest.NewApp(t, configure...)
	return fileAppFixture{t: t, app: app, api: apptest.WithBearer(app, app.Config.APIKey)}
}

func (f fileAppFixture) media(method, path string, body []byte) *httptest.ResponseRecorder {
	f.t.Helper()
	rec := httptest.NewRecorder()
	f.app.Router.ServeHTTP(rec, httptest.NewRequest(method, path, bytes.NewReader(body)))
	return rec
}

func (f fileAppFixture) createTrack() string {
	f.t.Helper()
	created := testkit.DecodeSuccess[struct {
		ID string `json:"id"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, "/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist", "duration_seconds": 42}, http.StatusCreated))
	return created.ID
}

func (f fileAppFixture) startUpload(path, filename string) (fileID, uploadURL string) {
	f.t.Helper()
	upload := testkit.DecodeSuccess[struct {
		FileID    string `json:"file_id"`
		UploadURL string `json:"upload_url"`
	}](f.t, testkit.Request(f.t, f.api, http.MethodPost, path, map[string]any{"filename": filename}, http.StatusCreated))
	return upload.FileID, upload.UploadURL
}

func TestPathBasedMediaURLs(t *testing.T) {
	// Arrange
	f := newFileApp(t)
	trackID := f.createTrack()
	image := testkit.CoverWebPBytes(t)
	startCover := func() (fileID, uploadURL string) {
		t.Helper()
		fileID, uploadURL = f.startUpload("/api/v1/tracks/"+trackID+"/cover/uploads", "cover.webp")
		require.Equal(t, http.StatusCreated, f.media(http.MethodPut, uploadURL, image).Code)
		return fileID, uploadURL
	}

	firstID, _ := startCover()
	var pendingKey string
	require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&pendingKey))
	require.Equal(t, http.StatusNotFound, f.media(http.MethodGet, "/media/public/"+pendingKey+".webp", nil).Code)

	// Act
	confirmed := testkit.DecodeSuccess[struct {
		CoverURL *string `json:"cover_url"`
	}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks/"+trackID+"/cover/uploads/"+firstID+"/confirm", nil, http.StatusOK))

	// Assert
	var objectKey string
	require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&objectKey))
	require.NotNil(t, confirmed.CoverURL)
	require.Equal(t, "/media/public/"+objectKey, *confirmed.CoverURL)

	served := f.media(http.MethodGet, *confirmed.CoverURL, nil)
	require.Equal(t, http.StatusOK, served.Code)
	require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, f.media(http.MethodGet, "/media/"+firstID, nil).Code)

	rangeRequest := httptest.NewRequest(http.MethodGet, *confirmed.CoverURL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	f.app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)

	secondID, _ := startCover()
	testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks/"+trackID+"/cover/uploads/"+secondID+"/confirm", nil, http.StatusOK)
	require.Equal(t, http.StatusNotFound, f.media(http.MethodGet, *confirmed.CoverURL, nil).Code)
	require.Equal(t, http.StatusNotFound, f.media(http.MethodGet, "/media/"+firstID, nil).Code)
}

func TestAppURLMediaFlow(t *testing.T) {
	// Arrange
	f := newFileApp(t, func(cfg *bootstrap.Config) {
		cfg.AppURL = "https://music.example.com/sound"
	})
	trackID := f.createTrack()
	fileID, uploadURL := f.startUpload("/api/v1/tracks/"+trackID+"/audio/uploads", "song.wav")
	putURL, err := url.Parse(uploadURL)
	require.NoError(t, err)
	require.Equal(t, "https://music.example.com/sound/media/"+fileID, putURL.Scheme+"://"+putURL.Host+putURL.Path)

	require.Equal(t, http.StatusCreated, f.media(http.MethodPut, "/media/"+fileID+"?"+putURL.RawQuery, testkit.ValidWAV()).Code)
	testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks/"+trackID+"/audio/uploads/"+fileID+"/confirm", nil, http.StatusOK)

	// Act
	audio := testkit.DecodeSuccess[struct {
		URL       string    `json:"url"`
		ExpiresAt time.Time `json:"expires_at"`
	}](t, testkit.Request(t, f.api, http.MethodGet, "/api/v1/tracks/"+trackID+"/audio", nil, http.StatusOK))

	// Assert
	require.True(t, audio.ExpiresAt.After(time.Now()))
	readURL, err := url.Parse(audio.URL)
	require.NoError(t, err)
	var objectKey string
	require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, fileID).Scan(&objectKey))
	require.Equal(t, "https://music.example.com/sound/media/private/"+objectKey, readURL.Scheme+"://"+readURL.Host+readURL.Path)
	require.NotEmpty(t, readURL.Query().Get("signature"))

	require.Equal(t, http.StatusForbidden, f.media(http.MethodGet, "/media/"+fileID, nil).Code)
	require.Equal(t, http.StatusForbidden, f.media(http.MethodGet, "/media/private/"+objectKey, nil).Code)
	rangeRequest := httptest.NewRequest(http.MethodGet, "/media/private/"+objectKey+"?"+readURL.RawQuery, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	f.app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
	require.Equal(t, "RIFF", rangeResponse.Body.String())
	legacyRange := httptest.NewRequest(http.MethodGet, "/media/"+fileID+"?"+readURL.RawQuery, nil)
	legacyRange.Header.Set("Range", "bytes=0-3")
	legacyResponse := httptest.NewRecorder()
	f.app.Router.ServeHTTP(legacyResponse, legacyRange)
	require.Equal(t, http.StatusPartialContent, legacyResponse.Code)
	require.True(t, strings.HasPrefix(audio.URL, "https://music.example.com/sound/media/private/"))
}

func TestNewUploadsUsePublicAndPrivateBuckets(t *testing.T) {
	f := newFileApp(t)
	start := func(path string, payload map[string]any) string {
		t.Helper()
		created := testkit.DecodeSuccess[struct {
			ID string `json:"id"`
		}](t, testkit.Request(t, f.api, http.MethodPost, path, payload, http.StatusCreated))
		return created.ID
	}
	uploadBucket := func(startPath, filename string) (string, string) {
		t.Helper()
		fileID, _ := f.startUpload(startPath, filename)
		var bucket, objectKey string
		require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT bucket, object_key FROM files WHERE id = ?`, fileID).Scan(&bucket, &objectKey))
		return bucket, objectKey
	}

	t.Run("should store new track audio in the private bucket", func(t *testing.T) {
		// Arrange
		trackID := start("/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist"})

		// Act
		bucket, objectKey := uploadBucket("/api/v1/tracks/"+trackID+"/audio/uploads", "song.wav")

		// Assert
		require.Equal(t, "private", bucket)
		require.Regexp(t, `^tracks/`+trackID+`/audio/[^/]+$`, objectKey)
	})
	t.Run("should store new covers in the public bucket", func(t *testing.T) {
		// Arrange
		trackID := start("/api/v1/tracks", map[string]any{"title": "Song", "artist": "Artist"})
		playlistID := start("/api/v1/playlists", map[string]any{"name": "Mix"})
		collectionID := start("/api/v1/collections", map[string]any{"name": "Album", "type": "album"})

		// Act
		trackBucket, trackKey := uploadBucket("/api/v1/tracks/"+trackID+"/cover/uploads", "cover.webp")
		playlistBucket, playlistKey := uploadBucket("/api/v1/playlists/"+playlistID+"/cover/uploads", "cover.webp")
		collectionBucket, collectionKey := uploadBucket("/api/v1/collections/"+collectionID+"/cover/uploads", "cover.webp")

		// Assert
		require.Equal(t, "public", trackBucket)
		require.Regexp(t, `^tracks/`+trackID+`/cover/[^/]+$`, trackKey)
		require.Equal(t, "public", playlistBucket)
		require.Regexp(t, `^playlists/`+playlistID+`/cover/[^/]+$`, playlistKey)
		require.Equal(t, "public", collectionBucket)
		require.Regexp(t, `^collections/`+collectionID+`/cover/[^/]+$`, collectionKey)
	})
}

func TestReadyFilesPublishReadablePaths(t *testing.T) {
	f := newFileApp(t)
	storageRoot := f.app.Config.FileStorageRoot

	t.Run("should publish verified track audio under the private bucket", func(t *testing.T) {
		// Arrange
		trackID := f.createTrack()
		fileID, uploadURL := f.startUpload("/api/v1/tracks/"+trackID+"/audio/uploads", "song.mp3")
		require.Equal(t, http.StatusCreated, f.media(http.MethodPut, uploadURL, testkit.ValidWAV()).Code)
		var pendingKey string
		require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, fileID).Scan(&pendingKey))
		_, err := os.Stat(filepath.Join(storageRoot, "private", pendingKey+".wav"))
		require.ErrorIs(t, err, os.ErrNotExist)

		// Act
		testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks/"+trackID+"/audio/uploads/"+fileID+"/confirm", nil, http.StatusOK)

		// Assert
		var objectKey string
		require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, fileID).Scan(&objectKey))
		require.Equal(t, pendingKey+".wav", objectKey)
		published := filepath.Join(storageRoot, "private", filepath.FromSlash(objectKey))
		info, err := os.Stat(published)
		require.NoError(t, err)
		require.False(t, info.IsDir())
		require.Equal(t, int64(len(testkit.ValidWAV())), info.Size())
	})

	t.Run("should publish verified covers under the public bucket", func(t *testing.T) {
		// Arrange
		image := testkit.CoverWebPBytes(t)
		trackID := f.createTrack()
		fileID, uploadURL := f.startUpload("/api/v1/tracks/"+trackID+"/cover/uploads", "cover.png")
		require.Equal(t, http.StatusCreated, f.media(http.MethodPut, uploadURL, image).Code)

		// Act
		testkit.Request(t, f.api, http.MethodPost, "/api/v1/tracks/"+trackID+"/cover/uploads/"+fileID+"/confirm", nil, http.StatusOK)

		// Assert
		var objectKey string
		require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, fileID).Scan(&objectKey))
		require.Regexp(t, `^tracks/`+trackID+`/cover/[^/]+\.webp$`, objectKey)
		_, err := os.Stat(filepath.Join(storageRoot, "public", filepath.FromSlash(objectKey)))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, f.media(http.MethodGet, "/media/"+fileID, nil).Code)

		for _, kind := range []string{"playlists", "collections"} {
			payload := map[string]any{"name": "Mix"}
			if kind == "collections" {
				payload = map[string]any{"name": "Album", "type": "album"}
			}
			created := testkit.DecodeSuccess[struct {
				ID string `json:"id"`
			}](t, testkit.Request(t, f.api, http.MethodPost, "/api/v1/"+kind, payload, http.StatusCreated))
			coverID, coverURL := f.startUpload("/api/v1/"+kind+"/"+created.ID+"/cover/uploads", "cover.webp")
			require.Equal(t, http.StatusCreated, f.media(http.MethodPut, coverURL, image).Code)
			testkit.Request(t, f.api, http.MethodPost, "/api/v1/"+kind+"/"+created.ID+"/cover/uploads/"+coverID+"/confirm", nil, http.StatusOK)
			require.NoError(t, f.app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, coverID).Scan(&objectKey))
			require.Regexp(t, `^`+kind+`/`+created.ID+`/cover/[^/]+\.webp$`, objectKey)
			_, err = os.Stat(filepath.Join(storageRoot, "public", filepath.FromSlash(objectKey)))
			require.NoError(t, err)
		}
	})
}

func TestCurrentFilesUseReadableLayout(t *testing.T) {
	f := newFileApp(t)
	storageRoot := f.app.Config.FileStorageRoot
	// Arrange
	fileID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	bucket, objectKey := "public", "tracks/legacy/cover/old.webp"
	require.NoError(t, os.MkdirAll(filepath.Join(storageRoot, "public", "tracks", "legacy", "cover"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(storageRoot, "public", "tracks", "legacy", "cover", "old.webp"), []byte("legacy-cover"), 0o600))
	_, err := f.app.Pool.ExecContext(t.Context(), `INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,state,created_at,confirmation_deadline,verified_media_type,actual_size) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, fileID, bucket, objectKey, "cover.webp", `["image/webp"]`, 100, "ready", 1, 2, "image/webp", 12)
	require.NoError(t, err)

	// Act
	rec := f.media(http.MethodGet, "/media/"+fileID, nil)
	pathBased := f.media(http.MethodGet, "/media/public/"+objectKey, nil)

	// Assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "legacy-cover", rec.Body.String())
	require.Equal(t, "public, max-age=86400", rec.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, pathBased.Code, pathBased.Body.String())
}
