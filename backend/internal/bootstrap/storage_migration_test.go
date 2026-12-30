package bootstrap_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestStartupMigratesExistingFiles(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "test.db")
	storageRoot := filepath.Join(root, "files")
	prepared := apptest.PrepareApp(t, func(cfg *bootstrap.Config) {
		cfg.DatabasePath = dbPath
		cfg.FileStorageRoot = storageRoot
	})
	seed := prepared.Pool

	trackID := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	playlistID := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	collectionID := "dddddddd-dddd-dddd-dddd-dddddddddddd"
	audioID := "11111111-1111-1111-1111-111111111111"
	trackCoverID := "22222222-2222-2222-2222-222222222222"
	playlistCoverID := "33333333-3333-3333-3333-333333333333"
	collectionCoverID := "44444444-4444-4444-4444-444444444444"
	pendingID := "55555555-5555-5555-5555-555555555555"

	audioKey := "tracks/" + trackID + "/audio/legacy-audio"
	trackCoverKey := "tracks/" + trackID + "/cover/legacy-cover"
	playlistCoverKey := "playlists/" + playlistID + "/cover/legacy-cover"
	collectionCoverKey := "collections/" + collectionID + "/cover/legacy-cover"
	pendingKey := "tracks/" + trackID + "/cover/legacy-pending"

	seedReadyFile(t, seed, storageRoot, audioID, "track-audio", audioKey, "song.wav", `["audio/wav"]`, "audio/wav", []byte("legacy-audio"))
	seedReadyFile(t, seed, storageRoot, trackCoverID, "covers", trackCoverKey, "cover.webp", `["image/webp"]`, "image/webp", []byte("track-cover"))
	seedReadyFile(t, seed, storageRoot, playlistCoverID, "covers", playlistCoverKey, "cover.webp", `["image/webp"]`, "image/webp", []byte("playlist-cover"))
	seedReadyFile(t, seed, storageRoot, collectionCoverID, "covers", collectionCoverKey, "cover.webp", `["image/webp"]`, "image/webp", []byte("collection-cover"))
	_, err := seed.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,validator_id,byte_limit,state,created_at,confirmation_deadline) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		pendingID, "covers", pendingKey, "cover.webp", `["image/webp"]`, "cover-webp", 5<<20, "pending", 1, time.Now().Add(time.Hour).UnixNano())
	require.NoError(t, err)

	_, err = seed.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at,audio_file_id,cover_file_id) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		trackID, "Legacy Song", "Artist", audioKey, 12, "ready", 1, 1, audioID, trackCoverID)
	require.NoError(t, err)
	_, err = seed.Exec(`INSERT INTO playlists(id,name,created_at,updated_at,cover_file_id) VALUES(?,?,?,?,?)`, playlistID, "Legacy Mix", 1, 1, playlistCoverID)
	require.NoError(t, err)
	_, err = seed.Exec(`INSERT INTO collections(id,name,type,created_at,updated_at,cover_file_id) VALUES(?,?,?,?,?,?)`, collectionID, "Legacy Album", "album", 1, 1, collectionCoverID)
	require.NoError(t, err)
	_, err = seed.Exec(`INSERT INTO collection_tracks(collection_id,track_id,position,added_at) VALUES(?,?,?,?)`, collectionID, trackID, 0, 1)
	require.NoError(t, err)

	repo := filesqlite.NewRepository(seed)
	legacyStore, err := filelocal.NewWithLookups(storageRoot, filelocal.LookupFromRepository(repo, map[string]bool{"public": true, "private": false}), nil, "")
	require.NoError(t, err)
	signedAudio, err := legacyStore.CreateReadURL(context.Background(), repository.ReadURLInput{
		File:      repository.FileLocation{FileID: audioID, Bucket: "track-audio", ObjectKey: audioKey},
		ExpiresAt: time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	pendingPut, err := legacyStore.CreatePutURL(context.Background(), repository.PutURLInput{
		File:      repository.FileLocation{FileID: pendingID, Bucket: "covers", ObjectKey: pendingKey},
		ExpiresAt: time.Now().Add(time.Hour),
		ByteLimit: 5 << 20,
	})
	require.NoError(t, err)

	app := prepared.Start()
	api := apptest.WithBearer(app, app.Config.APIKey)

	t.Run("should move ready files onto readable paths and keep File IDs", func(t *testing.T) {
		// Arrange
		// Startup already migrated the seeded files.

		// Act
		assertMigrated(t, app, audioID, "private", audioKey+".wav")
		assertMigrated(t, app, trackCoverID, "public", trackCoverKey+".webp")
		assertMigrated(t, app, playlistCoverID, "public", playlistCoverKey+".webp")
		assertMigrated(t, app, collectionCoverID, "public", collectionCoverKey+".webp")

		// Assert
		_, err := os.Stat(filepath.Join(storageRoot, "private", filepath.FromSlash(audioKey+".wav")))
		require.NoError(t, err)
		_, err = os.Stat(filepath.Join(storageRoot, "public", filepath.FromSlash(trackCoverKey+".webp")))
		require.NoError(t, err)
		entries, err := os.ReadDir(filepath.Join(storageRoot, "objects"))
		if !os.IsNotExist(err) {
			require.NoError(t, err)
			require.Empty(t, entries)
		}
	})

	t.Run("should preserve library relationships and keep files accessible", func(t *testing.T) {
		// Arrange
		// The migrated Track, Playlist, and Collection remain addressable by File ID.

		// Act
		track := testkit.DecodeSuccess[struct {
			ID          string  `json:"id"`
			AudioFileID *string `json:"audio_file_id"`
			CoverURL    *string `json:"cover_url"`
		}](t, testkit.Request(t, api, http.MethodGet, "/api/v1/tracks/"+trackID, nil, http.StatusOK))
		testkit.Request(t, api, http.MethodGet, "/api/v1/playlists/"+playlistID, nil, http.StatusOK)
		testkit.Request(t, api, http.MethodGet, "/api/v1/collections/"+collectionID, nil, http.StatusOK)

		// Assert
		require.Equal(t, trackID, track.ID)
		require.NotNil(t, track.AudioFileID)
		require.Equal(t, audioID, *track.AudioFileID)
		require.NotNil(t, track.CoverURL)
		require.Equal(t, "/media/public/"+trackCoverKey+".webp", *track.CoverURL)

		cover := httptest.NewRecorder()
		app.Router.ServeHTTP(cover, httptest.NewRequest(http.MethodGet, *track.CoverURL, nil))
		require.Equal(t, http.StatusOK, cover.Code, cover.Body.String())
		require.Equal(t, "track-cover", cover.Body.String())
		require.Equal(t, http.StatusOK, mediaStatus(app, "/media/"+trackCoverID))
		require.Equal(t, http.StatusOK, mediaStatus(app, "/media/"+playlistCoverID))
		require.Equal(t, http.StatusOK, mediaStatus(app, "/media/"+collectionCoverID))

		audio := testkit.DecodeSuccess[struct {
			URL string `json:"url"`
		}](t, testkit.Request(t, api, http.MethodGet, "/api/v1/tracks/"+trackID+"/audio", nil, http.StatusOK))
		played := httptest.NewRecorder()
		app.Router.ServeHTTP(played, httptest.NewRequest(http.MethodGet, audio.URL, nil))
		require.Equal(t, http.StatusOK, played.Code, played.Body.String())
		require.Equal(t, "legacy-audio", played.Body.String())
	})

	t.Run("should keep an unexpired signed URL working after startup migration", func(t *testing.T) {
		// Arrange
		parsed, err := url.Parse(signedAudio.URL)
		require.NoError(t, err)

		// Act
		played := httptest.NewRecorder()
		app.Router.ServeHTTP(played, httptest.NewRequest(http.MethodGet, "/media/"+audioID+"?"+parsed.RawQuery, nil))

		// Assert
		require.Equal(t, http.StatusOK, played.Code, played.Body.String())
		require.Equal(t, "legacy-audio", played.Body.String())
	})

	t.Run("should keep a pending upload confirmable after startup migration", func(t *testing.T) {
		// Arrange
		var bucket, objectKey, state string
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT bucket, object_key, state FROM files WHERE id = ?`, pendingID).Scan(&bucket, &objectKey, &state))
		require.Equal(t, "public", bucket)
		require.Equal(t, pendingKey, objectKey)
		require.Equal(t, "pending", state)

		put := httptest.NewRecorder()
		app.Router.ServeHTTP(put, httptest.NewRequest(http.MethodPut, pendingPut, bytes.NewReader(testkit.CoverWebPBytes(t))))
		require.Equal(t, http.StatusCreated, put.Code, put.Body.String())

		// Act
		testkit.Request(t, api, http.MethodPost, "/api/v1/tracks/"+trackID+"/cover/uploads/"+pendingID+"/confirm", nil, http.StatusOK)

		// Assert
		require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT bucket, object_key, state FROM files WHERE id = ?`, pendingID).Scan(&bucket, &objectKey, &state))
		require.Equal(t, "public", bucket)
		require.Equal(t, pendingKey+".webp", objectKey)
		require.Equal(t, "ready", state)
	})
}

func mediaStatus(app *apptest.App, path string) int {
	rec := httptest.NewRecorder()
	app.Router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func seedReadyFile(t *testing.T, db *database.Pool, storageRoot, id, bucket, objectKey, name, allowed, mediaType string, contents []byte) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO files(id,bucket,object_key,original_name,allowed_media_types,byte_limit,state,created_at,confirmation_deadline,verified_media_type,actual_size) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		id, bucket, objectKey, name, allowed, 50<<20, "ready", 1, 2, mediaType, len(contents))
	require.NoError(t, err)
	sum := sha256.Sum256([]byte(strconv.Itoa(len(bucket)) + ":" + bucket + objectKey))
	require.NoError(t, os.MkdirAll(filepath.Join(storageRoot, "objects"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(storageRoot, "objects", hex.EncodeToString(sum[:])), contents, 0o600))
}

func assertMigrated(t *testing.T, app *apptest.App, id, bucket, objectKey string) {
	t.Helper()
	var gotBucket, gotKey, state string
	require.NoError(t, app.Pool.QueryRowContext(t.Context(), `SELECT bucket, object_key, state FROM files WHERE id = ?`, id).Scan(&gotBucket, &gotKey, &state))
	require.Equal(t, bucket, gotBucket)
	require.Equal(t, objectKey, gotKey)
	require.Equal(t, "ready", state)
}
