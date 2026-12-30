package bootstrap

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
)

const (
	envPrefix           = "MY_SOUND_"
	defaultDatabasePath = "data/plot.db"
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

	appURL, err := parseAppURL(os.Getenv("APP_URL"))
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

// parseAppURL validates APP_URL. An empty value is the local development
// default and leaves generated media URLs origin-relative. A configured value
// must be an absolute http or https URL; a path prefix is kept so reverse
// proxies can mount the app under a base path.
func parseAppURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("APP_URL is invalid: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("APP_URL must be an absolute http or https URL")
	}
	if parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("APP_URL must be an absolute http or https URL")
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(parsed.Path, "/"))
	if parsed.Path != "" && parsed.Path != "/" && cleaned != strings.TrimSuffix(parsed.Path, "/") {
		return "", fmt.Errorf("APP_URL path must not contain empty, current, or parent segments")
	}
	parsed.Path = strings.TrimSuffix(cleaned, "/")
	if parsed.Path == "/" {
		parsed.Path = ""
	}
	parsed.RawPath = ""
	return strings.TrimSuffix(parsed.String(), "/"), nil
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
