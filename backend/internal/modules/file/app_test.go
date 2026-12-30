package file

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

const coverWebP = "UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoCAAIAAUAmJaACdLoB+AADsAD+8ut//NgVzXPv9//S4P0uD9Lg/9KQAAA="

func testWAV() []byte {
	wav := []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x44\xac\x00\x00\x88\x58\x01\x00\x02\x00\x10\x00data\x00\x00\x00\x00")
	wav = append(wav, make([]byte, 88200)...)
	binary.LittleEndian.PutUint32(wav[4:8], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:44], uint32(len(wav)-44))
	return wav
}

func authenticatedRequest(t *testing.T, app *apptest.App, method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if authenticated {
		req.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
	}
	if method == http.MethodPost && authenticated {
		req.Header.Set("Content-Type", "application/json")
	}
	app.Router.ServeHTTP(rec, req)
	return rec
}

func TestPathBasedMediaURLs(t *testing.T) {
	// Arrange
	app := apptest.NewApp(t)
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		return authenticatedRequest(t, app, method, path, body, authenticated)
	}

	created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist"}`), true)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var track struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))

	image, err := base64.StdEncoding.DecodeString(coverWebP)
	require.NoError(t, err)
	startCover := func() (fileID, uploadURL string) {
		t.Helper()
		started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads", []byte(`{"filename":"cover.webp"}`), true)
		require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
		var upload struct {
			Data struct {
				FileID string `json:"file_id"`
				URL    string `json:"upload_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
		require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, image, false).Code)
		return upload.Data.FileID, upload.Data.URL
	}

	firstID, _ := startCover()
	var pendingKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&pendingKey))
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/public/"+pendingKey+".webp", nil, false).Code)

	// Act
	confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads/"+firstID+"/confirm", nil, true)

	// Assert
	require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())
	var confirmed struct {
		Data struct {
			CoverURL *string `json:"cover_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(confirm.Body.Bytes(), &confirmed))
	var objectKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, firstID).Scan(&objectKey))
	require.NotNil(t, confirmed.Data.CoverURL)
	require.Equal(t, "/media/public/"+objectKey, *confirmed.Data.CoverURL)

	served := request(http.MethodGet, *confirmed.Data.CoverURL, nil, false)
	require.Equal(t, http.StatusOK, served.Code)
	require.Equal(t, "public, max-age=86400", served.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+firstID, nil, false).Code)

	rangeRequest := httptest.NewRequest(http.MethodGet, *confirmed.Data.CoverURL, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)

	secondID, _ := startCover()
	require.Equal(t, http.StatusOK, request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads/"+secondID+"/confirm", nil, true).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, *confirmed.Data.CoverURL, nil, false).Code)
	require.Equal(t, http.StatusNotFound, request(http.MethodGet, "/media/"+firstID, nil, false).Code)
}

func TestAppURLMediaFlow(t *testing.T) {
	// Arrange
	app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
		cfg.AppURL = "https://music.example.com/sound"
	})
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if authenticated {
			req.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
		}
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		app.Router.ServeHTTP(rec, req)
		return rec
	}

	created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist","duration_seconds":42}`), true)
	require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
	var track struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))

	started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads", []byte(`{"filename":"song.wav"}`), true)
	require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
	var upload struct {
		Data struct {
			FileID string `json:"file_id"`
			URL    string `json:"upload_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
	putURL, err := url.Parse(upload.Data.URL)
	require.NoError(t, err)
	require.Equal(t, "https://music.example.com/sound/media/"+upload.Data.FileID, putURL.Scheme+"://"+putURL.Host+putURL.Path)

	wav := testWAV()
	require.Equal(t, http.StatusCreated, request(http.MethodPut, "/media/"+upload.Data.FileID+"?"+putURL.RawQuery, wav, false).Code)
	confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads/"+upload.Data.FileID+"/confirm", nil, true)
	require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())

	// Act
	audioRec := request(http.MethodGet, "/api/v1/tracks/"+track.Data.ID+"/audio", nil, true)

	// Assert
	require.Equal(t, http.StatusOK, audioRec.Code, audioRec.Body.String())
	var audio struct {
		Data struct {
			URL       string    `json:"url"`
			ExpiresAt time.Time `json:"expires_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(audioRec.Body.Bytes(), &audio))
	require.True(t, audio.Data.ExpiresAt.After(time.Now()))
	readURL, err := url.Parse(audio.Data.URL)
	require.NoError(t, err)
	var objectKey string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&objectKey))
	require.Equal(t, "https://music.example.com/sound/media/private/"+objectKey, readURL.Scheme+"://"+readURL.Host+readURL.Path)
	require.NotEmpty(t, readURL.Query().Get("signature"))

	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/"+upload.Data.FileID, nil, false).Code)
	require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/media/private/"+objectKey, nil, false).Code)
	rangeRequest := httptest.NewRequest(http.MethodGet, "/media/private/"+objectKey+"?"+readURL.RawQuery, nil)
	rangeRequest.Header.Set("Range", "bytes=0-3")
	rangeResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(rangeResponse, rangeRequest)
	require.Equal(t, http.StatusPartialContent, rangeResponse.Code)
	require.Equal(t, "RIFF", rangeResponse.Body.String())
	legacyRange := httptest.NewRequest(http.MethodGet, "/media/"+upload.Data.FileID+"?"+readURL.RawQuery, nil)
	legacyRange.Header.Set("Range", "bytes=0-3")
	legacyResponse := httptest.NewRecorder()
	app.Router.ServeHTTP(legacyResponse, legacyRange)
	require.Equal(t, http.StatusPartialContent, legacyResponse.Code)
	require.True(t, strings.HasPrefix(audio.Data.URL, "https://music.example.com/sound/media/private/"))
}

func TestNewUploadsUsePublicAndPrivateBuckets(t *testing.T) {
	app := apptest.NewApp(t)
	request := func(method, path string, body []byte) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
		if method == http.MethodPost {
			req.Header.Set("Content-Type", "application/json")
		}
		app.Router.ServeHTTP(rec, req)
		return rec
	}
	start := func(path, payload string) string {
		t.Helper()
		rec := request(http.MethodPost, path, []byte(payload))
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var created struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
		return created.Data.ID
	}
	uploadBucket := func(startPath, payload string) (string, string) {
		t.Helper()
		rec := request(http.MethodPost, startPath, []byte(payload))
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var upload struct {
			Data struct {
				FileID string `json:"file_id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &upload))
		var bucket, objectKey string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT bucket, object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&bucket, &objectKey))
		return bucket, objectKey
	}

	t.Run("should store new track audio in the private bucket", func(t *testing.T) {
		// Arrange
		trackID := start("/api/v1/tracks", `{"title":"Song","artist":"Artist"}`)

		// Act
		bucket, objectKey := uploadBucket("/api/v1/tracks/"+trackID+"/audio/uploads", `{"filename":"song.wav"}`)

		// Assert
		require.Equal(t, "private", bucket)
		require.Regexp(t, `^tracks/`+trackID+`/audio/[^/]+$`, objectKey)
	})
	t.Run("should store new covers in the public bucket", func(t *testing.T) {
		// Arrange
		trackID := start("/api/v1/tracks", `{"title":"Song","artist":"Artist"}`)
		playlistID := start("/api/v1/playlists", `{"name":"Mix"}`)
		collectionID := start("/api/v1/collections", `{"name":"Album","type":"album"}`)

		// Act
		trackBucket, trackKey := uploadBucket("/api/v1/tracks/"+trackID+"/cover/uploads", `{"filename":"cover.webp"}`)
		playlistBucket, playlistKey := uploadBucket("/api/v1/playlists/"+playlistID+"/cover/uploads", `{"filename":"cover.webp"}`)
		collectionBucket, collectionKey := uploadBucket("/api/v1/collections/"+collectionID+"/cover/uploads", `{"filename":"cover.webp"}`)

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
	app := apptest.NewApp(t)
	storageRoot := app.Config.FileStorageRoot
	request := func(method, path string, body []byte, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		return authenticatedRequest(t, app, method, path, body, authenticated)
	}

	t.Run("should publish verified track audio under the private bucket", func(t *testing.T) {
		// Arrange
		created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist"}`), true)
		require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
		var track struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))
		started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads", []byte(`{"filename":"song.mp3"}`), true)
		require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
		var upload struct {
			Data struct {
				FileID string `json:"file_id"`
				URL    string `json:"upload_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
		require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, testWAV(), false).Code)
		var pendingKey string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&pendingKey))
		_, err := os.Stat(filepath.Join(storageRoot, "private", pendingKey+".wav"))
		require.ErrorIs(t, err, os.ErrNotExist)

		// Act
		confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/audio/uploads/"+upload.Data.FileID+"/confirm", nil, true)

		// Assert
		require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())
		var objectKey string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&objectKey))
		require.Equal(t, pendingKey+".wav", objectKey)
		published := filepath.Join(storageRoot, "private", filepath.FromSlash(objectKey))
		info, err := os.Stat(published)
		require.NoError(t, err)
		require.False(t, info.IsDir())
		require.Equal(t, int64(len(testWAV())), info.Size())
	})

	t.Run("should publish verified covers under the public bucket", func(t *testing.T) {
		// Arrange
		image, err := base64.StdEncoding.DecodeString(coverWebP)
		require.NoError(t, err)
		created := request(http.MethodPost, "/api/v1/tracks", []byte(`{"title":"Song","artist":"Artist"}`), true)
		require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
		var track struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))

		started := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads", []byte(`{"filename":"cover.png"}`), true)
		require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
		var upload struct {
			Data struct {
				FileID string `json:"file_id"`
				URL    string `json:"upload_url"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
		require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, image, false).Code)
		// Act
		confirm := request(http.MethodPost, "/api/v1/tracks/"+track.Data.ID+"/cover/uploads/"+upload.Data.FileID+"/confirm", nil, true)

		// Assert
		require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())

		var objectKey string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&objectKey))
		require.Regexp(t, `^tracks/`+track.Data.ID+`/cover/[^/]+\.webp$`, objectKey)
		_, err = os.Stat(filepath.Join(storageRoot, "public", filepath.FromSlash(objectKey)))
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, request(http.MethodGet, "/media/"+upload.Data.FileID, nil, false).Code)

		for _, kind := range []string{"playlists", "collections"} {
			payload := []byte(`{"name":"Mix"}`)
			if kind == "collections" {
				payload = []byte(`{"name":"Album","type":"album"}`)
			}
			created = request(http.MethodPost, "/api/v1/"+kind, payload, true)
			require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
			require.NoError(t, json.Unmarshal(created.Body.Bytes(), &track))
			started = request(http.MethodPost, "/api/v1/"+kind+"/"+track.Data.ID+"/cover/uploads", []byte(`{"filename":"cover.webp"}`), true)
			require.Equal(t, http.StatusCreated, started.Code, started.Body.String())
			require.NoError(t, json.Unmarshal(started.Body.Bytes(), &upload))
			require.Equal(t, http.StatusCreated, request(http.MethodPut, upload.Data.URL, image, false).Code)
			confirm = request(http.MethodPost, "/api/v1/"+kind+"/"+track.Data.ID+"/cover/uploads/"+upload.Data.FileID+"/confirm", nil, true)
			require.Equal(t, http.StatusOK, confirm.Code, confirm.Body.String())
			require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT object_key FROM files WHERE id = ?`, upload.Data.FileID).Scan(&objectKey))
			require.Regexp(t, `^`+kind+`/`+track.Data.ID+`/cover/[^/]+\.webp$`, objectKey)
			_, err = os.Stat(filepath.Join(storageRoot, "public", filepath.FromSlash(objectKey)))
			require.NoError(t, err)
		}
	})
}

func TestCurrentFilesUseReadableLayout(t *testing.T) {
	app := apptest.NewApp(t)
	storageRoot := app.Config.FileStorageRoot
	// Arrange
	fileID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	bucket, objectKey := "public", "tracks/legacy/cover/old.webp"
	require.NoError(t, os.MkdirAll(filepath.Join(storageRoot, "public", "tracks", "legacy", "cover"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(storageRoot, "public", "tracks", "legacy", "cover", "old.webp"), []byte("legacy-cover"), 0o600))
	_, err := app.Pool.ExecContext(t.Context(), `INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,state,created_at,confirmation_deadline,verified_media_type,actual_size) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, fileID, bucket, objectKey, "cover.webp", `["image/webp"]`, 100, "ready", 1, 2, "image/webp", 12)
	require.NoError(t, err)

	// Act
	rec := httptest.NewRecorder()
	app.Router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/"+fileID, nil))
	pathBased := httptest.NewRecorder()
	app.Router.ServeHTTP(pathBased, httptest.NewRequest(http.MethodGet, "/media/public/"+objectKey, nil))

	// Assert
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, "legacy-cover", rec.Body.String())
	require.Equal(t, "public, max-age=86400", rec.Header().Get("Cache-Control"))
	require.Equal(t, http.StatusOK, pathBased.Code, pathBased.Body.String())
}
