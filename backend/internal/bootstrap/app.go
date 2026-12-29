package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	authhttp "github.com/larb26656/plot/backend/internal/modules/auth/adapter/http"
	authsqlite "github.com/larb26656/plot/backend/internal/modules/auth/adapter/sqlite"
	authsvc "github.com/larb26656/plot/backend/internal/modules/auth/service"
	trackhttp "github.com/larb26656/plot/backend/internal/modules/track/adapter/http"
	tracksqlite "github.com/larb26656/plot/backend/internal/modules/track/adapter/sqlite"
	tracksvc "github.com/larb26656/plot/backend/internal/modules/track/service"
	"github.com/larb26656/plot/backend/internal/platform/apidocs"
	"github.com/larb26656/plot/backend/internal/platform/database"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
	"github.com/larb26656/plot/backend/internal/platform/http/middleware"
)

// App owns the process-wide dependencies of the running API.
type App struct {
	Pool      *database.Pool
	Router    *gin.Engine
	closeOnce sync.Once
}

var configureJSONValidator sync.Once

func New(ctx context.Context) (*App, error) {
	cfg, err := LoadConfig()
	if err != nil {
		return nil, err
	}
	return NewWithConfig(ctx, cfg)
}

func NewWithConfig(ctx context.Context, cfg Config) (*App, error) {
	pool, err := database.NewPool(ctx, cfg.DatabasePath)
	if err != nil {
		return nil, err
	}

	configureJSONValidator.Do(func() {
		if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
			v.RegisterTagNameFunc(func(field reflect.StructField) string {
				name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
				if name == "-" {
					return ""
				}
				return name
			})
		}
	})

	authService := authsvc.New(authsqlite.NewRepository(pool), pool, authsvc.Config{
		Username:   cfg.Auth.Username,
		Password:   cfg.Auth.Password,
		JWTSecret:  cfg.Auth.JWTSecret,
		AccessTTL:  cfg.Auth.AccessTTL,
		RefreshTTL: cfg.Auth.RefreshTTL,
	})

	r := httpx.NewRouter()
	httpx.ServeWeb(r, cfg.WebRoot)
	apidocs.Register(r)

	r.GET("/healthz", health)

	api := r.Group("/api/v1")
	authhttp.NewHandler(authService).RegisterRoutes(api.Group("/auth"))
	tracks := api.Group("/tracks", middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey))
	trackhttp.NewHandler(tracksvc.New(tracksqlite.NewRepository(pool))).RegisterRoutes(tracks)

	return &App{Pool: pool, Router: r}, nil
}

func (a *App) Close() {
	a.closeOnce.Do(func() {
		if a.Pool != nil {
			if err := a.Pool.Close(); err != nil {
				slog.Error("close database pool", "error", err)
			}
		}
	})
}

func Run(ctx context.Context) error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	app, err := NewWithConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer app.Close()

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: app.Router}
	errCh := make(chan error, 1)
	go func() {
		fmt.Println("listening on", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		err := <-errCh
		if err == nil || err == http.ErrServerClosed {
			return nil
		}
		return err
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// @Summary Health check
// @Tags Health
// @Produce json
// @Success 200 {object} healthResponse
// @Router /healthz [get]
func health(c *gin.Context) { c.JSON(http.StatusOK, healthResponse{Status: "ok"}) }

type healthResponse struct {
	Status string `json:"status"`
}
