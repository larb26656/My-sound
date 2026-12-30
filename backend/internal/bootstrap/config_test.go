package bootstrap

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setRequiredAuthEnv(t *testing.T) {
	t.Helper()
	t.Setenv("MY_SOUND_USERNAME", "admin")
	t.Setenv("MY_SOUND_PASSWORD", "secret")
	t.Setenv("MY_SOUND_JWT_SECRET", "jwt-test-secret")
}

func TestLoadConfigDefaults(t *testing.T) {
	// Arrange
	setRequiredAuthEnv(t)
	t.Setenv("DATABASE_PATH", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("APP_URL", "")
	t.Setenv("MY_SOUND_ACCESS_TTL", "")
	t.Setenv("MY_SOUND_REFRESH_TTL", "")

	// Act
	cfg, err := LoadConfig()
	// Assert
	require.NoError(t, err)
	require.Equal(t, defaultDatabasePath, cfg.DatabasePath)
	require.Equal(t, defaultHTTPAddr, cfg.HTTPAddr)
	require.Equal(t, "admin", cfg.Auth.Username)
	require.Equal(t, "secret", cfg.Auth.Password)
	require.Equal(t, "jwt-test-secret", cfg.Auth.JWTSecret)
	require.Equal(t, defaultAccessTTL, cfg.Auth.AccessTTL)
	require.Equal(t, defaultRefreshTTL, cfg.Auth.RefreshTTL)
	require.Empty(t, cfg.AppURL)
}

func TestLoadConfigFromEnv(t *testing.T) {
	// Arrange
	setRequiredAuthEnv(t)
	t.Setenv("DATABASE_PATH", "var/library.db")
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("MY_SOUND_API_KEY", "dev-secret")
	t.Setenv("MY_SOUND_USERNAME", "reader")
	t.Setenv("MY_SOUND_PASSWORD", "pass")
	t.Setenv("MY_SOUND_JWT_SECRET", "super-secret")
	t.Setenv("MY_SOUND_ACCESS_TTL", "5m")
	t.Setenv("MY_SOUND_REFRESH_TTL", "48h")

	// Act
	cfg, err := LoadConfig()
	// Assert
	require.NoError(t, err)
	require.Equal(t, "var/library.db", cfg.DatabasePath)
	require.Equal(t, ":9090", cfg.HTTPAddr)
	require.Equal(t, "dev-secret", cfg.APIKey)
	require.Equal(t, "reader", cfg.Auth.Username)
	require.Equal(t, "pass", cfg.Auth.Password)
	require.Equal(t, "super-secret", cfg.Auth.JWTSecret)
	require.Equal(t, 5*time.Minute, cfg.Auth.AccessTTL)
	require.Equal(t, 48*time.Hour, cfg.Auth.RefreshTTL)
}

func TestLoadConfigAPIKeyEmptyWhenUnset(t *testing.T) {
	// Arrange
	setRequiredAuthEnv(t)
	t.Setenv("MY_SOUND_API_KEY", "")

	// Act
	cfg, err := LoadConfig()
	// Assert
	require.NoError(t, err)
	require.Empty(t, cfg.APIKey)
}

func TestLoadConfigRequiresAuthCredentials(t *testing.T) {
	// Arrange
	t.Setenv("MY_SOUND_USERNAME", "")
	t.Setenv("MY_SOUND_PASSWORD", "secret")
	t.Setenv("MY_SOUND_JWT_SECRET", "jwt")

	// Act & Assert
	_, err := LoadConfig()
	require.Error(t, err)

	t.Setenv("MY_SOUND_USERNAME", "admin")
	t.Setenv("MY_SOUND_PASSWORD", "")
	_, err = LoadConfig()
	require.Error(t, err)

	t.Setenv("MY_SOUND_PASSWORD", "secret")
	t.Setenv("MY_SOUND_JWT_SECRET", "")
	_, err = LoadConfig()
	require.Error(t, err)
}

func TestLoadConfigInvalidDurationFallsBack(t *testing.T) {
	// Arrange
	setRequiredAuthEnv(t)
	t.Setenv("MY_SOUND_ACCESS_TTL", "nope")
	t.Setenv("MY_SOUND_REFRESH_TTL", "0s")

	// Act
	cfg, err := LoadConfig()
	// Assert
	require.NoError(t, err)
	require.Equal(t, defaultAccessTTL, cfg.Auth.AccessTTL)
	require.Equal(t, defaultRefreshTTL, cfg.Auth.RefreshTTL)
}

func TestLoadConfigAppURL(t *testing.T) {
	t.Run("defaults to empty so local URLs stay origin-relative", func(t *testing.T) {
		setRequiredAuthEnv(t)
		t.Setenv("APP_URL", "")

		cfg, err := LoadConfig()

		require.NoError(t, err)
		require.Empty(t, cfg.AppURL)
	})
	t.Run("accepts an origin and a base path", func(t *testing.T) {
		setRequiredAuthEnv(t)
		t.Setenv("APP_URL", "https://music.example.com/sound/")

		cfg, err := LoadConfig()

		require.NoError(t, err)
		require.Equal(t, "https://music.example.com/sound", cfg.AppURL)
	})
	t.Run("rejects invalid values", func(t *testing.T) {
		setRequiredAuthEnv(t)
		for _, raw := range []string{
			"not-a-url",
			"ftp://music.example.com",
			"https://",
			"/relative",
			"https://music.example.com/sound?x=1",
			"https://music.example.com/sound#frag",
			"https://user:pass@music.example.com",
			"https://music.example.com/sound/../admin",
		} {
			t.Setenv("APP_URL", raw)
			_, err := LoadConfig()
			require.Error(t, err, raw)
		}
	})
}
