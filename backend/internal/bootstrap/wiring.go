package bootstrap

import (
	"context"
	"path/filepath"

	"github.com/gin-gonic/gin"

	authsqlite "github.com/larb26656/My-sound/backend/internal/modules/auth/adapter/sqlite"
	authsvc "github.com/larb26656/My-sound/backend/internal/modules/auth/service"
	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	librarysqlite "github.com/larb26656/My-sound/backend/internal/modules/library/adapter/sqlite"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/library/collection/adapter/sqlite"
	collectionsvc "github.com/larb26656/My-sound/backend/internal/modules/library/collection/service"
	librarysvc "github.com/larb26656/My-sound/backend/internal/modules/library/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/library/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/library/track/service"
	playbacksqlite "github.com/larb26656/My-sound/backend/internal/modules/playback/adapter/sqlite"
	playbacksvc "github.com/larb26656/My-sound/backend/internal/modules/playback/service"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	playlistservice "github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	radiosqlite "github.com/larb26656/My-sound/backend/internal/modules/radio/adapter/sqlite"
	radiosvc "github.com/larb26656/My-sound/backend/internal/modules/radio/service"
	"github.com/larb26656/My-sound/backend/internal/platform/database"
	"github.com/larb26656/My-sound/backend/internal/platform/http/middleware"
)

type dependencies struct {
	auth         *authsvc.Service
	media        *filelocal.Store
	tracks       *tracksvc.Service
	playback     *playbacksvc.Service
	playlists    *playlistservice.Service
	radio        *radiosvc.Service
	collections  *collectionsvc.Service
	authenticate gin.HandlerFunc
}

func wireDependencies(ctx context.Context, cfg Config, pool *database.Pool) (dependencies, error) {
	authService := authsvc.New(authsqlite.NewRepository(pool), pool, authsvc.Config{
		Username:   cfg.Auth.Username,
		Password:   cfg.Auth.Password,
		JWTSecret:  cfg.Auth.JWTSecret,
		AccessTTL:  cfg.Auth.AccessTTL,
		RefreshTTL: cfg.Auth.RefreshTTL,
	})

	fileRepo := filesqlite.NewRepository(pool)
	// New uploads use public and private. Old bucket names stay registered so
	// in-flight signed URLs and any leftover hashed objects remain usable.
	buckets := map[string]bool{"public": true, "private": false, "covers": true, "track-audio": false}
	root := cfg.FileStorageRoot
	if root == "" {
		root = filepath.Join(filepath.Dir(cfg.DatabasePath), "files")
	}
	store, err := filelocal.NewWithLookups(root, filelocal.LookupFromRepository(fileRepo, buckets), filelocal.LocationLookupFromRepository(fileRepo, buckets), cfg.AppURL)
	if err != nil {
		return dependencies{}, err
	}
	files, err := filesvc.New(fileRepo, store, filesvc.Config{
		Buckets:      buckets,
		Validators:   map[string]filesvc.Validator{"cover-webp": filesvc.ValidateCover},
		MaxByteLimit: cfg.FileByteLimit,
		MaxLifetime:  cfg.FileMaxLifetime,
	})
	if err != nil {
		return dependencies{}, err
	}
	if err := files.MigrateExisting(ctx); err != nil {
		return dependencies{}, err
	}

	library := librarysvc.New(tracksqlite.NewRepository(pool), collectionsqlite.NewRepository(pool), librarysqlite.NewTrackViews(pool), files, pool)

	return dependencies{
		auth:         authService,
		media:        store,
		tracks:       library.Tracks(),
		playback:     playbacksvc.New(playbacksqlite.NewRepository(pool), library, pool),
		playlists:    playlistservice.New(playlistsqlite.NewRepository(pool), library, pool).WithFiles(files),
		radio:        radiosvc.New(radiosqlite.NewRepository(pool)),
		collections:  library.Collections(),
		authenticate: middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey),
	}, nil
}
