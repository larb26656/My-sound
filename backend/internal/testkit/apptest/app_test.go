package apptest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/larb26656/My-sound/backend/internal/testkit/apptest"
	"github.com/stretchr/testify/require"
)

func TestNewApp(t *testing.T) {
	t.Run("should serve health when constructed with defaults", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t)

		// Act
		recorder := httptest.NewRecorder()
		app.Router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		// Assert
		require.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("should authenticate with the default test credentials", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t)

		// Act
		login := testkit.DecodeSuccess[map[string]any](t, jsonRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "admin",
			"password": "secret",
		}, http.StatusOK))
		listed := authorizedRequest(t, app, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK)

		// Assert
		require.NotEmpty(t, login["access_token"])
		require.Equal(t, http.StatusOK, listed.Code)
	})

	t.Run("should keep track data independent across app instances", func(t *testing.T) {
		// Arrange
		first := apptest.NewApp(t)
		second := apptest.NewApp(t)
		created := testkit.DecodeSuccess[map[string]any](t, authorizedRequest(t, first, http.MethodPost, "/api/v1/tracks", map[string]any{
			"title": "Isolated", "artist": "Factory", "duration_seconds": 12,
		}, http.StatusCreated))

		// Act
		listed := testkit.Decode[trackList](t, authorizedRequest(t, second, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK))

		// Assert
		require.NotEmpty(t, created["id"])
		require.Empty(t, listed.Data)
	})

	t.Run("should keep file storage independent across app instances", func(t *testing.T) {
		// Arrange
		first := apptest.NewApp(t)
		second := apptest.NewApp(t)
		marker := filepath.Join(first.Config.FileStorageRoot, "marker.txt")
		require.NoError(t, os.WriteFile(marker, []byte("first"), 0o600))

		// Act
		_, err := os.Stat(filepath.Join(second.Config.FileStorageRoot, "marker.txt"))

		// Assert
		require.NotEqual(t, first.Config.FileStorageRoot, second.Config.FileStorageRoot)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("should apply production Goose Migrations", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t)

		// Act
		var tracksTable string
		err := app.Pool.QueryRowContext(context.Background(), `SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'tracks'`).Scan(&tracksTable)

		// Assert
		require.NoError(t, err)
		require.Equal(t, "tracks", tracksTable)
	})

	t.Run("should apply configuration overrides before construction", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
			cfg.APIKey = "override-secret"
			cfg.Auth.Username = "reader"
			cfg.Auth.Password = "override-pass"
		})

		// Act
		login := testkit.DecodeSuccess[map[string]any](t, jsonRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "reader",
			"password": "override-pass",
		}, http.StatusOK))
		denied := httptest.NewRecorder()
		defaultKey := httptest.NewRequest(http.MethodGet, "/api/v1/tracks", nil)
		defaultKey.Header.Set("Authorization", "Bearer test-secret")
		app.Router.ServeHTTP(denied, defaultKey)
		allowed := authorizedRequest(t, app, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK)

		// Assert
		require.NotEmpty(t, login["access_token"])
		require.Equal(t, http.StatusUnauthorized, denied.Code)
		require.Equal(t, http.StatusOK, allowed.Code)
	})

	t.Run("should apply an explicit empty API key override", func(t *testing.T) {
		// Arrange
		app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
			cfg.APIKey = ""
		})

		// Act
		apiKeyRequest := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/tracks", nil)
		request.Header.Set("Authorization", "Bearer test-secret")
		app.Router.ServeHTTP(apiKeyRequest, request)
		login := testkit.DecodeSuccess[map[string]any](t, jsonRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "admin",
			"password": "secret",
		}, http.StatusOK))

		// Assert
		require.Empty(t, app.Config.APIKey)
		require.Equal(t, http.StatusUnauthorized, apiKeyRequest.Code)
		require.NotEmpty(t, login["access_token"])
	})

	t.Run("should migrate the overridden database path", func(t *testing.T) {
		// Arrange
		dbPath := filepath.Join(t.TempDir(), "override.db")
		app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
			cfg.DatabasePath = dbPath
		})
		testkit.DecodeSuccess[map[string]any](t, authorizedRequest(t, app, http.MethodPost, "/api/v1/tracks", map[string]any{
			"title": "On override", "artist": "Factory", "duration_seconds": 8,
		}, http.StatusCreated))

		// Act
		_, err := os.Stat(dbPath)
		var count int
		queryErr := app.Pool.QueryRowContext(context.Background(), `SELECT count(*) FROM tracks`).Scan(&count)

		// Assert
		require.NoError(t, err)
		require.Equal(t, dbPath, app.Config.DatabasePath)
		require.NoError(t, queryErr)
		require.Equal(t, 1, count)
	})

	t.Run("should use an overridden file storage root", func(t *testing.T) {
		// Arrange
		storageRoot := filepath.Join(t.TempDir(), "custom-files")
		app := apptest.NewApp(t, func(cfg *bootstrap.Config) {
			cfg.FileStorageRoot = storageRoot
		})

		// Act
		_, err := os.Stat(filepath.Join(storageRoot, "staging"))

		// Assert
		require.Equal(t, storageRoot, app.Config.FileStorageRoot)
		require.NoError(t, err)
	})

	t.Run("should ignore environment variables when constructing defaults", func(t *testing.T) {
		// Arrange
		envDB := filepath.Join(t.TempDir(), "from-env.db")
		t.Setenv("MY_SOUND_USERNAME", "env-user")
		t.Setenv("MY_SOUND_PASSWORD", "env-pass")
		t.Setenv("MY_SOUND_JWT_SECRET", "env-jwt")
		t.Setenv("MY_SOUND_API_KEY", "env-secret")
		t.Setenv("DATABASE_PATH", envDB)
		t.Setenv("MY_SOUND_FILE_STORAGE_ROOT", t.TempDir())
		app := apptest.NewApp(t)

		// Act
		login := testkit.DecodeSuccess[map[string]any](t, jsonRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "admin",
			"password": "secret",
		}, http.StatusOK))
		envLogin := jsonRequest(t, app, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"username": "env-user",
			"password": "env-pass",
		}, http.StatusUnauthorized)
		defaultKey := authorizedRequest(t, app, http.MethodGet, "/api/v1/tracks", nil, http.StatusOK)
		envKey := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/api/v1/tracks", nil)
		request.Header.Set("Authorization", "Bearer env-secret")
		app.Router.ServeHTTP(envKey, request)
		_, envDBErr := os.Stat(envDB)

		// Assert
		require.NotEmpty(t, login["access_token"])
		require.Equal(t, http.StatusUnauthorized, envLogin.Code)
		require.Equal(t, http.StatusOK, defaultKey.Code)
		require.Equal(t, http.StatusUnauthorized, envKey.Code)
		require.ErrorIs(t, envDBErr, os.ErrNotExist)
		require.NotEqual(t, envDB, app.Config.DatabasePath)
	})

	t.Run("should close the application and remove temporary resources", func(t *testing.T) {
		// Arrange
		var pool interface{ Ping() error }
		var dbPath, storageRoot string
		t.Run("construct", func(t *testing.T) {
			app := apptest.NewApp(t)
			pool = app.Pool.DB
			dbPath = app.Config.DatabasePath
			storageRoot = app.Config.FileStorageRoot
			require.NoError(t, app.Pool.Ping())
			_, err := os.Stat(storageRoot)
			require.NoError(t, err)
		})

		// Act
		pingErr := pool.Ping()
		_, dbErr := os.Stat(dbPath)
		_, storageErr := os.Stat(storageRoot)

		// Assert
		require.Error(t, pingErr)
		require.ErrorIs(t, dbErr, os.ErrNotExist)
		require.ErrorIs(t, storageErr, os.ErrNotExist)
	})
}

func TestPrepareApp(t *testing.T) {
	t.Run("should return a construction error when the database path is empty", func(t *testing.T) {
		// Arrange
		prepared := apptest.PrepareApp(t, func(cfg *bootstrap.Config) {
			cfg.DatabasePath = ""
		})

		// Act
		app, err := prepared.TryStart()

		// Assert
		require.Nil(t, app)
		require.EqualError(t, err, "database path must not be empty")
	})

	t.Run("should return a construction error when AppURL is invalid", func(t *testing.T) {
		// Arrange
		prepared := apptest.PrepareApp(t, func(cfg *bootstrap.Config) {
			cfg.AppURL = "not-a-url"
		})

		// Act
		app, err := prepared.TryStart()

		// Assert
		require.Nil(t, app)
		require.EqualError(t, err, "APP_URL must be an absolute http or https URL")
	})

	t.Run("should return a construction error when the schema is unmigrated", func(t *testing.T) {
		// Arrange
		prepared := apptest.PrepareApp(t)
		cfg := prepared.Config
		cfg.DatabasePath = filepath.Join(t.TempDir(), "unmigrated.db")

		// Act
		app, err := apptest.OpenApp(t, cfg)

		// Assert
		require.Nil(t, app)
		require.Error(t, err)
	})

	t.Run("should start the application after preexisting data is prepared", func(t *testing.T) {
		// Arrange
		prepared := apptest.PrepareApp(t)
		trackID := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
		_, err := prepared.Pool.Exec(`INSERT INTO tracks(id,title,artist,audio_key,duration_seconds,state,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`,
			trackID, "Prepared", "Factory", "audio/prepared", 9, "draft", 1, 1)
		require.NoError(t, err)

		// Act
		app := prepared.Start()
		got := testkit.DecodeSuccess[map[string]any](t, authorizedRequest(t, app, http.MethodGet, "/api/v1/tracks/"+trackID, nil, http.StatusOK))

		// Assert
		require.Equal(t, trackID, got["id"])
		require.Equal(t, "Prepared", got["title"])
	})

	t.Run("should migrate the overridden database path before startup", func(t *testing.T) {
		// Arrange
		dbPath := filepath.Join(t.TempDir(), "prepared-override.db")
		prepared := apptest.PrepareApp(t, func(cfg *bootstrap.Config) {
			cfg.DatabasePath = dbPath
		})

		// Act
		var tracksTable string
		err := prepared.Pool.QueryRowContext(context.Background(), `SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'tracks'`).Scan(&tracksTable)
		_, statErr := os.Stat(dbPath)

		// Assert
		require.NoError(t, err)
		require.Equal(t, "tracks", tracksTable)
		require.NoError(t, statErr)
		require.Equal(t, dbPath, prepared.Config.DatabasePath)
	})
}

type trackList struct {
	Data []map[string]any `json:"data"`
}

func jsonRequest(t *testing.T, app *apptest.App, method, path string, body any, status int) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	request := httptest.NewRequest(method, path, bytes.NewReader(raw))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, request)
	require.Equal(t, status, recorder.Code, recorder.Body.String())
	return recorder
}

func authorizedRequest(t *testing.T, app *apptest.App, method, path string, body any, status int) *httptest.ResponseRecorder {
	t.Helper()
	var raw []byte
	if body != nil {
		var err error
		raw, err = json.Marshal(body)
		require.NoError(t, err)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(raw))
	request.Header.Set("Authorization", "Bearer "+app.Config.APIKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	app.Router.ServeHTTP(recorder, request)
	require.Equal(t, status, recorder.Code, recorder.Body.String())
	return recorder
}
