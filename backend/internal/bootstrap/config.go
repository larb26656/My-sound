package bootstrap

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/larb26656/My-sound/backend/internal/platform/appurl"
)

const (
	envPrefix           = "MY_SOUND_"
	defaultDatabasePath = "data/my-sound.db"
	defaultHTTPAddr     = ":8080"
	defaultAccessTTL    = 15 * time.Minute
	defaultRefreshTTL   = 7 * 24 * time.Hour
)

// Config holds process settings loaded from the environment.
type Config struct {
	DatabasePath    string
	HTTPAddr        string
	WebRoot         string
	FileStorageRoot string
	FileByteLimit   int64
	FileMaxLifetime time.Duration
	// AppURL is the externally accessible application origin or base URL.
	// Empty keeps local media URLs origin-relative.
	AppURL string
	// APIKey is an optional shared Bearer secret for /api/v1.
	// Empty disables the API-key auth path; JWT login remains required.
	APIKey string
	Auth   AuthConfig
}

// AuthConfig holds login and JWT Session settings.
type AuthConfig struct {
	Username   string
	Password   string
	JWTSecret  string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// LoadConfig reads settings from the environment. Username, password, and
// JWT secret are required and must be non-empty.
func LoadConfig() (Config, error) {
	username := appEnv("USERNAME")
	password := appEnv("PASSWORD")
	jwtSecret := appEnv("JWT_SECRET")
	if username == "" || password == "" || jwtSecret == "" {
		return Config{}, fmt.Errorf("%sUSERNAME, %sPASSWORD, and %sJWT_SECRET are required", envPrefix, envPrefix, envPrefix)
	}

	appURL, err := appurl.Parse(os.Getenv("APP_URL"))
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabasePath:    envString("DATABASE_PATH", defaultDatabasePath),
		HTTPAddr:        envString("HTTP_ADDR", defaultHTTPAddr),
		WebRoot:         os.Getenv("WEB_ROOT"),
		FileStorageRoot: appEnvString("FILE_STORAGE_ROOT", "data/files"),
		FileByteLimit:   appEnvInt64("FILE_BYTE_LIMIT"),
		FileMaxLifetime: appEnvDuration("FILE_MAX_LIFETIME", 24*time.Hour),
		AppURL:          appURL,
		APIKey:          appEnv("API_KEY"),
		Auth: AuthConfig{
			Username:   username,
			Password:   password,
			JWTSecret:  jwtSecret,
			AccessTTL:  appEnvDuration("ACCESS_TTL", defaultAccessTTL),
			RefreshTTL: appEnvDuration("REFRESH_TTL", defaultRefreshTTL),
		},
	}, nil
}

func appEnv(key string) string {
	return os.Getenv(envPrefix + key)
}

func appEnvInt64(key string) int64 {
	value, _ := strconv.ParseInt(appEnv(key), 10, 64)
	return value
}

func envString(key, fallback string) string {
	if raw := os.Getenv(key); raw != "" {
		return raw
	}
	return fallback
}

func appEnvString(key, fallback string) string {
	if raw := appEnv(key); raw != "" {
		return raw
	}
	return fallback
}

func appEnvDuration(key string, fallback time.Duration) time.Duration {
	raw := appEnv(key)
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}
