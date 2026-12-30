package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	"github.com/larb26656/My-sound/backend/internal/modules/file/api"
	"github.com/larb26656/My-sound/backend/internal/modules/file/domain"
	"github.com/larb26656/My-sound/backend/internal/modules/file/repository"
	storemocks "github.com/larb26656/My-sound/backend/internal/modules/file/repository/mocks"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestMigrateExisting(t *testing.T) {
	t.Run("should move a ready cover to the public layout with a verified extension", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "11111111-1111-1111-1111-111111111111"
		objectKey := "tracks/track-1/cover/cover-1"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "covers",
			ObjectKey:         objectKey,
			OriginalName:      "cover.webp",
			AllowedMediaTypes: `["image/webp"]`,
			State:             "ready",
			VerifiedMediaType: "image/webp",
			ActualSize:        12,
			Contents:          []byte("legacy-cover"),
		})

		// Act
		err := f.service.MigrateExisting(context.Background())

		// Assert
		require.NoError(t, err)
		var bucket, storedKey string
		require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT bucket, object_key FROM files WHERE id = ?`, fileID).Scan(&bucket, &storedKey))
		require.Equal(t, "public", bucket)
		require.Equal(t, objectKey+".webp", storedKey)
		published := filepath.Join(f.root, "public", "tracks", "track-1", "cover", "cover-1.webp")
		got, err := os.ReadFile(published)
		require.NoError(t, err)
		require.Equal(t, []byte("legacy-cover"), got)
	})

	t.Run("should move ready track audio to the private layout with a verified extension", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "22222222-2222-2222-2222-222222222222"
		objectKey := "tracks/track-1/audio/audio-1"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "track-audio",
			ObjectKey:         objectKey,
			OriginalName:      "song.wav",
			AllowedMediaTypes: `["audio/wav"]`,
			State:             "ready",
			VerifiedMediaType: "audio/wav",
			ActualSize:        11,
			Contents:          []byte("legacy-audio"),
		})

		// Act
		err := f.service.MigrateExisting(context.Background())

		// Assert
		require.NoError(t, err)
		var bucket, storedKey string
		require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT bucket, object_key FROM files WHERE id = ?`, fileID).Scan(&bucket, &storedKey))
		require.Equal(t, "private", bucket)
		require.Equal(t, objectKey+".wav", storedKey)
		published := filepath.Join(f.root, "private", "tracks", "track-1", "audio", "audio-1.wav")
		got, err := os.ReadFile(published)
		require.NoError(t, err)
		require.Equal(t, []byte("legacy-audio"), got)
	})

	t.Run("should keep a migrated file readable by File ID", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "33333333-3333-3333-3333-333333333333"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "covers",
			ObjectKey:         "playlists/playlist-1/cover/cover-1",
			OriginalName:      "cover.webp",
			AllowedMediaTypes: `["image/webp"]`,
			State:             "ready",
			VerifiedMediaType: "image/webp",
			ActualSize:        12,
			Contents:          []byte("legacy-cover"),
		})
		require.NoError(t, f.service.MigrateExisting(context.Background()))

		// Act
		read, err := f.service.GetReadURL(context.Background(), api.GetReadURLInput{FileID: fileID})
		require.NoError(t, err)
		opened, err := f.service.Open(context.Background(), fileID)
		require.NoError(t, err)
		defer func() { _ = opened.Close() }()
		body, err := io.ReadAll(opened)
		require.NoError(t, err)
		rec := httptest.NewRecorder()
		f.store.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, read.URL, nil))

		// Assert
		require.Equal(t, "/media/public/playlists/playlist-1/cover/cover-1.webp", read.URL)
		require.Equal(t, []byte("legacy-cover"), body)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, "legacy-cover", rec.Body.String())
		legacy := httptest.NewRecorder()
		f.store.ServeHTTP(legacy, httptest.NewRequest(http.MethodGet, "/media/"+fileID, nil))
		require.Equal(t, http.StatusOK, legacy.Code)
		require.Equal(t, "legacy-cover", legacy.Body.String())
	})

	t.Run("should keep a pending hashed upload confirmable", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		f.service.config.Validators = map[string]Validator{"example": func(_ context.Context, r io.Reader) (string, error) {
			b, err := io.ReadAll(r)
			if err != nil {
				return "", err
			}
			if string(b) != "valid" {
				return "", ErrInvalidContent
			}
			return "image/png", nil
		}}
		fileID := "44444444-4444-4444-4444-444444444444"
		objectKey := "tracks/track-1/cover/pending-1"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "covers",
			ObjectKey:         objectKey,
			OriginalName:      "cover.png",
			AllowedMediaTypes: `["image/png"]`,
			ValidatorID:       "example",
			State:             "pending",
			Contents:          []byte("valid"),
		})
		// Act
		require.NoError(t, f.service.MigrateExisting(context.Background()))
		confirmation, err := f.service.Confirm(context.Background(), fileID)

		// Assert
		require.NoError(t, err)
		require.Equal(t, "image/png", confirmation.File.MediaType)
		var bucket, storedKey, state string
		require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT bucket, object_key, state FROM files WHERE id = ?`, fileID).Scan(&bucket, &storedKey, &state))
		require.Equal(t, "public", bucket)
		require.Equal(t, objectKey+".png", storedKey)
		require.Equal(t, "ready", state)
		_, err = os.Stat(filepath.Join(f.root, "public", "tracks", "track-1", "cover", "pending-1.png"))
		require.NoError(t, err)
	})

	t.Run("should keep an unexpired signed read URL working after migration", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "55555555-5555-5555-5555-555555555555"
		objectKey := "tracks/track-1/audio/audio-2"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "track-audio",
			ObjectKey:         objectKey,
			OriginalName:      "song.mp3",
			AllowedMediaTypes: `["audio/mpeg"]`,
			State:             "ready",
			VerifiedMediaType: "audio/mpeg",
			ActualSize:        11,
			Contents:          []byte("legacy-audio"),
		})
		read, err := f.store.CreateReadURL(context.Background(), repository.ReadURLInput{
			File:      repository.FileLocation{FileID: fileID, Bucket: "track-audio", ObjectKey: objectKey},
			ExpiresAt: time.Now().Add(time.Hour),
		})
		require.NoError(t, err)
		parsed, err := url.Parse(read.URL)
		require.NoError(t, err)

		// Act
		require.NoError(t, f.service.MigrateExisting(context.Background()))
		after := httptest.NewRecorder()
		f.store.ServeHTTP(after, httptest.NewRequest(http.MethodGet, "/media/"+fileID+"?"+parsed.RawQuery, nil))

		// Assert
		require.Equal(t, http.StatusOK, after.Code, after.Body.String())
		require.Equal(t, "legacy-audio", after.Body.String())
	})

	t.Run("should keep an unexpired pending upload URL working after migration", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		f.service.config.Validators = map[string]Validator{"example": func(_ context.Context, r io.Reader) (string, error) {
			b, err := io.ReadAll(r)
			if err != nil {
				return "", err
			}
			if string(b) != "valid" {
				return "", ErrInvalidContent
			}
			return "image/png", nil
		}}
		fileID := "66666666-6666-6666-6666-666666666666"
		objectKey := "collections/collection-1/cover/pending-2"
		seedLegacyFile(t, f, legacyFile{
			ID:                fileID,
			Bucket:            "covers",
			ObjectKey:         objectKey,
			OriginalName:      "cover.png",
			AllowedMediaTypes: `["image/png"]`,
			ValidatorID:       "example",
			State:             "pending",
		})
		putURL, err := f.store.CreatePutURL(context.Background(), repository.PutURLInput{
			File:      repository.FileLocation{FileID: fileID, Bucket: "covers", ObjectKey: objectKey},
			ExpiresAt: time.Now().Add(time.Hour),
			ByteLimit: 100,
		})
		require.NoError(t, err)

		// Act
		require.NoError(t, f.service.MigrateExisting(context.Background()))
		put := httptest.NewRecorder()
		f.store.ServeHTTP(put, httptest.NewRequest(http.MethodPut, putURL, strings.NewReader("valid")))
		confirmation, err := f.service.Confirm(context.Background(), fileID)

		// Assert
		require.Equal(t, http.StatusCreated, put.Code, put.Body.String())
		require.NoError(t, err)
		require.Equal(t, "image/png", confirmation.File.MediaType)
	})

	t.Run("should resume after an interrupted migration and stay idempotent", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		firstID := "77777777-7777-7777-7777-777777777777"
		secondID := "88888888-8888-8888-8888-888888888888"
		seedLegacyFile(t, f, legacyFile{
			ID: firstID, Bucket: "covers", ObjectKey: "tracks/track-1/cover/cover-a",
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "ready",
			VerifiedMediaType: "image/webp", ActualSize: 5, Contents: []byte("first"),
		})
		seedLegacyFile(t, f, legacyFile{
			ID: secondID, Bucket: "covers", ObjectKey: "tracks/track-2/cover/cover-b",
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "ready",
			VerifiedMediaType: "image/webp", ActualSize: 6, Contents: []byte("second"),
		})
		failing := newFailOncePublishStore(t, f.store, secondID)
		svc, err := New(filesqlite.NewRepository(f.db), failing, Config{Buckets: map[string]bool{"public": true, "private": false}})
		require.NoError(t, err)

		// Act
		err = svc.MigrateExisting(context.Background())
		require.Error(t, err)
		require.NoError(t, svc.MigrateExisting(context.Background()))
		require.NoError(t, svc.MigrateExisting(context.Background()))

		// Assert
		for _, tc := range []struct {
			id, key, contents string
		}{
			{firstID, "tracks/track-1/cover/cover-a.webp", "first"},
			{secondID, "tracks/track-2/cover/cover-b.webp", "second"},
		} {
			var bucket, objectKey string
			require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT bucket, object_key FROM files WHERE id = ?`, tc.id).Scan(&bucket, &objectKey))
			require.Equal(t, "public", bucket)
			require.Equal(t, tc.key, objectKey)
			got, err := os.ReadFile(filepath.Join(f.root, "public", filepath.FromSlash(tc.key)))
			require.NoError(t, err)
			require.Equal(t, tc.contents, string(got))
		}
	})

	t.Run("should keep a rejected upload cleanable after migration", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "99999999-9999-9999-9999-999999999999"
		objectKey := "tracks/track-1/cover/rejected-1"
		seedLegacyFile(t, f, legacyFile{
			ID: fileID, Bucket: "covers", ObjectKey: objectKey,
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "rejected",
			Contents: []byte("bad-cover"),
		})
		// Act
		require.NoError(t, f.service.MigrateExisting(context.Background()))
		file, err := filesqlite.NewRepository(f.db).GetByID(context.Background(), fileID)
		require.NoError(t, err)
		require.NoError(t, f.store.Delete(context.Background(), repository.FileLocation{FileID: file.ID(), Bucket: file.Bucket(), ObjectKey: file.ObjectKey()}))

		// Assert
		require.Equal(t, "public", file.Bucket())
		_, err = f.store.Open(context.Background(), repository.FileLocation{FileID: file.ID(), Bucket: file.Bucket(), ObjectKey: file.ObjectKey()})
		require.ErrorIs(t, err, repository.ErrObjectNotFound)
	})

	t.Run("should migrate a deleted cover without making it readable", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
		objectKey := "tracks/track-1/cover/deleted-1"
		seedLegacyFile(t, f, legacyFile{
			ID: fileID, Bucket: "covers", ObjectKey: objectKey,
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "deleted",
			VerifiedMediaType: "image/webp", ActualSize: 12, Contents: []byte("legacy-cover"),
		})
		// Act
		require.NoError(t, f.service.MigrateExisting(context.Background()))
		rec := httptest.NewRecorder()
		f.store.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/media/"+fileID, nil))

		// Assert
		var bucket, storedKey, state string
		require.NoError(t, f.db.QueryRowContext(context.Background(), `SELECT bucket, object_key, state FROM files WHERE id = ?`, fileID).Scan(&bucket, &storedKey, &state))
		require.Equal(t, "public", bucket)
		require.Equal(t, objectKey+".webp", storedKey)
		require.Equal(t, "deleted", state)
		require.Equal(t, http.StatusNotFound, rec.Code)
		_, err := os.Stat(filepath.Join(f.root, "public", "tracks", "track-1", "cover", "deleted-1.webp"))
		require.NoError(t, err)
	})

	t.Run("should keep hashed objects when migration is interrupted", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		firstID := "cccccccc-cccc-cccc-cccc-cccccccccccc"
		secondID := "dddddddd-dddd-dddd-dddd-dddddddddddd"
		firstKey := "tracks/track-1/cover/cover-keep-a"
		secondKey := "tracks/track-2/cover/cover-keep-b"
		seedLegacyFile(t, f, legacyFile{
			ID: firstID, Bucket: "covers", ObjectKey: firstKey,
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "ready",
			VerifiedMediaType: "image/webp", ActualSize: 5, Contents: []byte("first"),
		})
		seedLegacyFile(t, f, legacyFile{
			ID: secondID, Bucket: "covers", ObjectKey: secondKey,
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "ready",
			VerifiedMediaType: "image/webp", ActualSize: 6, Contents: []byte("second"),
		})
		failing := newFailOncePublishStore(t, f.store, secondID)
		svc, err := New(filesqlite.NewRepository(f.db), failing, Config{Buckets: map[string]bool{"public": true, "private": false}})
		require.NoError(t, err)

		// Act
		err = svc.MigrateExisting(context.Background())

		// Assert
		require.Error(t, err)
		hashed, err := os.ReadFile(hashedObjectPath(f.root, "covers", secondKey))
		require.NoError(t, err)
		require.Equal(t, []byte("second"), hashed)

		require.NoError(t, svc.MigrateExisting(context.Background()))
		_, err = os.Stat(hashedObjectPath(f.root, "covers", firstKey))
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = os.Stat(hashedObjectPath(f.root, "covers", secondKey))
		require.ErrorIs(t, err, os.ErrNotExist)
		got, err := os.ReadFile(filepath.Join(f.root, "public", "tracks", "track-2", "cover", "cover-keep-b.webp"))
		require.NoError(t, err)
		require.Equal(t, []byte("second"), got)
	})

	t.Run("should remove leftover hashed objects after a successful migration", func(t *testing.T) {
		// Arrange
		f := newMigrateFixture(t)
		fileID := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
		objectKey := "tracks/track-1/cover/cover-clean"
		seedLegacyFile(t, f, legacyFile{
			ID: fileID, Bucket: "covers", ObjectKey: objectKey,
			OriginalName: "cover.webp", AllowedMediaTypes: `["image/webp"]`, State: "ready",
			VerifiedMediaType: "image/webp", ActualSize: 12, Contents: []byte("legacy-cover"),
		})
		hashed := hashedObjectPath(f.root, "covers", objectKey)
		_, err := os.Stat(hashed)
		require.NoError(t, err)

		// Act
		err = f.service.MigrateExisting(context.Background())

		// Assert
		require.NoError(t, err)
		_, err = os.Stat(hashed)
		require.ErrorIs(t, err, os.ErrNotExist)
		opened, err := f.service.Open(context.Background(), fileID)
		require.NoError(t, err)
		defer func() { _ = opened.Close() }()
		body, err := io.ReadAll(opened)
		require.NoError(t, err)
		require.Equal(t, []byte("legacy-cover"), body)
		legacy := httptest.NewRecorder()
		f.store.ServeHTTP(legacy, httptest.NewRequest(http.MethodGet, "/media/"+fileID, nil))
		require.Equal(t, http.StatusOK, legacy.Code)
		require.Equal(t, "legacy-cover", legacy.Body.String())
	})
}

func newFailOncePublishStore(t *testing.T, store repository.Store, failID string) *storemocks.MockStore {
	t.Helper()
	mock := storemocks.NewMockStore(gomock.NewController(t))
	failed := false
	mock.EXPECT().Publish(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, staged, published repository.FileLocation) error {
		if published.FileID == failID && !failed {
			failed = true
			return errors.New("interrupted publish")
		}
		return store.Publish(ctx, staged, published)
	}).AnyTimes()
	mock.EXPECT().Stage(gomock.Any(), gomock.Any()).DoAndReturn(store.Stage).AnyTimes()
	mock.EXPECT().DiscardHashedObjects(gomock.Any()).DoAndReturn(store.DiscardHashedObjects).AnyTimes()
	return mock
}

type migrateFixture struct {
	service *Service
	store   *local.Store
	repo    *filesqlite.Repository
	db      *database.Pool
	root    string
}

type legacyFile struct {
	ID                string
	Bucket            string
	ObjectKey         string
	OriginalName      string
	AllowedMediaTypes string
	ValidatorID       string
	State             string
	VerifiedMediaType string
	ActualSize        int64
	RejectionReason   string
	Contents          []byte
}

func newMigrateFixture(t *testing.T) migrateFixture {
	t.Helper()
	db := testkit.NewDatabase(t)
	repo := filesqlite.NewRepository(db)
	root := t.TempDir()
	buckets := map[string]bool{"public": true, "private": false}
	store, err := local.NewWithLookups(root, local.LookupFromRepository(repo, buckets), local.LocationLookupFromRepository(repo, buckets), "")
	require.NoError(t, err)
	svc, err := New(repo, store, Config{Buckets: buckets})
	require.NoError(t, err)
	return migrateFixture{service: svc, store: store, repo: repo, db: db, root: root}
}

func seedLegacyFile(t *testing.T, f migrateFixture, file legacyFile) {
	t.Helper()
	var mediaTypes []string
	require.NoError(t, json.Unmarshal([]byte(file.AllowedMediaTypes), &mediaTypes))
	now := time.Unix(0, 1).UTC()
	deadline := now.Add(time.Hour)
	if file.State == string(domain.Pending) {
		deadline = time.Now().UTC().Add(time.Hour)
	}
	pending, err := domain.RestoreFile(domain.StoredFile{
		ID: file.ID,
		NewFileInput: domain.NewFileInput{
			Bucket: file.Bucket, ObjectKey: file.ObjectKey, OriginalName: file.OriginalName,
			AllowedMediaTypes: mediaTypes, ValidatorID: file.ValidatorID, ByteLimit: 100,
			CreatedAt: now, ConfirmationDeadline: deadline,
		},
		State: domain.Pending,
	})
	require.NoError(t, err)
	require.NoError(t, f.repo.Create(context.Background(), pending))
	switch domain.State(file.State) {
	case domain.Pending:
	case domain.Ready, domain.Deleted:
		require.NoError(t, pending.MarkReady(file.VerifiedMediaType, file.ActualSize))
		require.NoError(t, f.repo.UpdateState(context.Background(), pending))
		if file.State == string(domain.Deleted) {
			require.NoError(t, pending.MarkDeleted())
			require.NoError(t, f.repo.UpdateState(context.Background(), pending))
		}
	case domain.Rejected:
		reason := file.RejectionReason
		if reason == "" {
			reason = "File content does not match the upload rule"
		}
		require.NoError(t, pending.Reject(reason))
		require.NoError(t, f.repo.UpdateState(context.Background(), pending))
	default:
		t.Fatalf("unsupported legacy file state %q", file.State)
	}
	if file.Contents == nil {
		return
	}
	require.NoError(t, os.MkdirAll(filepath.Join(f.root, "objects"), 0o700))
	require.NoError(t, os.WriteFile(hashedObjectPath(f.root, file.Bucket, file.ObjectKey), file.Contents, 0o600))
}

func hashedObjectPath(root, bucket, objectKey string) string {
	sum := sha256.Sum256([]byte(strconv.Itoa(len(bucket)) + ":" + bucket + objectKey))
	return filepath.Join(root, "objects", hex.EncodeToString(sum[:]))
}
