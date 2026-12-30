package bootstrap

import (
	"path/filepath"

	"github.com/gin-gonic/gin"

	authsqlite "github.com/larb26656/My-sound/backend/internal/modules/auth/adapter/sqlite"
	authsvc "github.com/larb26656/My-sound/backend/internal/modules/auth/service"
	collectionsqlite "github.com/larb26656/My-sound/backend/internal/modules/collection/adapter/sqlite"
	collectionsvc "github.com/larb26656/My-sound/backend/internal/modules/collection/service"
	filelocal "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/local"
	filesqlite "github.com/larb26656/My-sound/backend/internal/modules/file/adapter/sqlite"
	filesvc "github.com/larb26656/My-sound/backend/internal/modules/file/service"
	playbacksqlite "github.com/larb26656/My-sound/backend/internal/modules/playback/adapter/sqlite"
	playbacksvc "github.com/larb26656/My-sound/backend/internal/modules/playback/service"
	playlistsqlite "github.com/larb26656/My-sound/backend/internal/modules/playlist/adapter/sqlite"
	playlistservice "github.com/larb26656/My-sound/backend/internal/modules/playlist/service"
	radiosqlite "github.com/larb26656/My-sound/backend/internal/modules/radio/adapter/sqlite"
	radiosvc "github.com/larb26656/My-sound/backend/internal/modules/radio/service"
	tracksqlite "github.com/larb26656/My-sound/backend/internal/modules/track/adapter/sqlite"
	tracksvc "github.com/larb26656/My-sound/backend/internal/modules/track/service"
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

func wireDependencies(cfg Config, pool *database.Pool) (dependencies, error) {
	authService := authsvc.New(authsqlite.NewRepository(pool), pool, authsvc.Config{
		Username:   cfg.Auth.Username,
		Password:   cfg.Auth.Password,
		JWTSecret:  cfg.Auth.JWTSecret,
		AccessTTL:  cfg.Auth.AccessTTL,
		RefreshTTL: cfg.Auth.RefreshTTL,
	})

	fileRepo := filesqlite.NewRepository(pool)
	buckets := map[string]bool{"track-audio": false, "covers": true}
	root := cfg.FileStorageRoot
	if root == "" {
		root = filepath.Join(filepath.Dir(cfg.DatabasePath), "files")
	}
	store, err := filelocal.New(root, filelocal.LookupFromRepository(fileRepo, buckets))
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

	trackService := tracksvc.New(tracksqlite.NewRepository(pool)).WithFiles(files, pool)
	playbackService := playbacksvc.New(playbacksqlite.NewRepository(pool), trackService, pool)
	collectionService := collectionsvc.New(collectionsqlite.NewRepository(pool), trackService, files, pool)
	trackService.WithCollections(collectionService)

	return dependencies{
		auth:         authService,
		media:        store,
		tracks:       trackService,
		playback:     playbackService,
		playlists:    playlistservice.New(playlistsqlite.NewRepository(pool), trackService, pool).WithFiles(files),
		radio:        radiosvc.New(radiosqlite.NewRepository(pool)),
		collections:  collectionService,
		authenticate: middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey),
	}, nil
}
