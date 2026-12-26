package service_test

import (
	"net/http"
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

type testService struct {
	*file.Service
	http.Handler
}

func newService(db *database.Pool, cfg testFileConfig) (*testService, error) {
	storage, err := localstorage.New(cfg.Root)
	if err != nil {
		return nil, err
	}
	service, err := file.New(db, filesqlite.NewRepository(db), storage, file.Config{
		ByteLimit:   cfg.ByteLimit,
		MaxLifetime: cfg.MaxLifetime,
		Now:         cfg.Now,
		Validators:  cfg.Validators,
	})
	if err != nil {
		return nil, err
	}
	return &testService{Service: service, Handler: storage.Handler(service, cfg.Now)}, nil
}
