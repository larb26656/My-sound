package service_test

import (
	"time"

	"github.com/larb26656/plot/backend/internal/modules/file/adapter/localstorage"
	filesqlite "github.com/larb26656/plot/backend/internal/modules/file/adapter/sqlite"
	file "github.com/larb26656/plot/backend/internal/modules/file/service"
	"github.com/larb26656/plot/backend/internal/platform/database"
)

type testFileConfig struct {
	Root        string
	ByteLimit   int64
	MaxLifetime time.Duration
	Now         func() time.Time
	Validators  map[string]file.Validator
}

func newService(db *database.Pool, cfg testFileConfig) (*file.Service, error) {
	storage, err := localstorage.New(cfg.Root)
	if err != nil {
		return nil, err
	}
	return file.New(db, filesqlite.NewRepository(db), storage, file.Config{
		ByteLimit:   cfg.ByteLimit,
		MaxLifetime: cfg.MaxLifetime,
		Now:         cfg.Now,
		Validators:  cfg.Validators,
	})
}
