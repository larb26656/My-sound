// Package apptest constructs the production application for tests.
// It lives beside testkit so adapter tests can keep importing testkit without
// cycling through bootstrap.
package apptest

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/larb26656/My-sound/backend/internal/bootstrap"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/testkit"
	"github.com/stretchr/testify/require"
)

const (
	defaultTestAPIKey     = "test-secret"
	defaultTestUsername   = "admin"
	defaultTestPassword   = "secret"
	defaultTestJWTSecret  = "jwt-test-secret"
	defaultTestAccessTTL  = 15 * time.Minute
	defaultTestRefreshTTL = 7 * 24 * time.Hour
)

// App is an assembled production application with isolated test resources.
type App struct {
	*bootstrap.App
	Config bootstrap.Config
}

// NewApp constructs the production application with deterministic test defaults.
// Optional configure functions run before database initialization so callers can
// override individual fields, including explicit zero values.
func NewApp(t testing.TB, configure ...func(*bootstrap.Config)) *App {
	t.Helper()
	prepared := PrepareApp(t, configure...)
	app, err := prepared.TryStart()
	require.NoError(t, err)
	return app
}

// PreparedApp holds a migrated database that a test can seed before startup.
type PreparedApp struct {
	t      testing.TB
	Config bootstrap.Config
	Pool   *database.Pool
}

// PrepareApp applies test defaults and overrides, migrates the final database
// path, and leaves the schema ready for data that must exist before startup.
func PrepareApp(t testing.TB, configure ...func(*bootstrap.Config)) *PreparedApp {
	t.Helper()
	cfg := defaultAppConfig(t)
	for _, apply := range configure {
		apply(&cfg)
	}

	prepared := &PreparedApp{t: t, Config: cfg}
	if cfg.DatabasePath != "" {
		pool, err := database.NewPool(context.Background(), cfg.DatabasePath)
		require.NoError(t, err)
		testkit.Migrate(t, pool.DB)
		prepared.Pool = pool
	}
	t.Cleanup(func() {
		if prepared.Pool != nil {
			require.NoError(t, prepared.Pool.Close())
			prepared.Pool = nil
		}
	})
	return prepared
}

// Start constructs the production application from a prepared database.
func (p *PreparedApp) Start() *App {
	p.t.Helper()
	app, err := p.TryStart()
	require.NoError(p.t, err)
	return app
}

// TryStart constructs the production application and returns construction errors.
func (p *PreparedApp) TryStart() (*App, error) {
	p.t.Helper()
	return p.start()
}

func (p *PreparedApp) start() (*App, error) {
	if p.Pool != nil {
		if err := p.Pool.Close(); err != nil {
			return nil, err
		}
		p.Pool = nil
	}
	return OpenApp(p.t, p.Config)
}

// OpenApp constructs the production application from an explicit config.
// The database schema must already exist; this does not apply Goose Migrations.
func OpenApp(t testing.TB, cfg bootstrap.Config) (*App, error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	app, err := bootstrap.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	t.Cleanup(app.Close)
	return &App{App: app, Config: cfg}, nil
}

func defaultAppConfig(t testing.TB) bootstrap.Config {
	t.Helper()
	root := t.TempDir()
	return bootstrap.Config{
		DatabasePath:    filepath.Join(root, "test.db"),
		HTTPAddr:        ":0",
		FileStorageRoot: filepath.Join(root, "files"),
		APIKey:          defaultTestAPIKey,
		Auth: bootstrap.AuthConfig{
			Username:   defaultTestUsername,
			Password:   defaultTestPassword,
			JWTSecret:  defaultTestJWTSecret,
			AccessTTL:  defaultTestAccessTTL,
			RefreshTTL: defaultTestRefreshTTL,
		},
	}
}
