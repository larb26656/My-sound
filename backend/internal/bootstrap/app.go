package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"path/filepath"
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
	filelocalstorage "github.com/larb26656/plot/backend/internal/modules/file/adapter/localstorage"
	filesqlite "github.com/larb26656/plot/backend/internal/modules/file/adapter/sqlite"
	fileapi "github.com/larb26656/plot/backend/internal/modules/file/api"
	fileservice "github.com/larb26656/plot/backend/internal/modules/file/service"
	noteshttp "github.com/larb26656/plot/backend/internal/modules/notes/adapter/http"
	notessqlite "github.com/larb26656/plot/backend/internal/modules/notes/adapter/sqlite"
	notessvc "github.com/larb26656/plot/backend/internal/modules/notes/service"
	orderhttp "github.com/larb26656/plot/backend/internal/modules/order/adapter/http"
	ordersqlite "github.com/larb26656/plot/backend/internal/modules/order/adapter/sqlite"
	ordersvc "github.com/larb26656/plot/backend/internal/modules/order/service"
	producthttp "github.com/larb26656/plot/backend/internal/modules/product/adapter/http"
	productpublic "github.com/larb26656/plot/backend/internal/modules/product/adapter/publicapi"
	productsqlite "github.com/larb26656/plot/backend/internal/modules/product/adapter/sqlite"
	productsvc "github.com/larb26656/plot/backend/internal/modules/product/service"
	"github.com/larb26656/plot/backend/internal/platform/apidocs"
	"github.com/larb26656/plot/backend/internal/platform/database"
	httpx "github.com/larb26656/plot/backend/internal/platform/http"
	"github.com/larb26656/plot/backend/internal/platform/http/middleware"
)

// App owns the process-wide dependencies of the running API.
type App struct {
	Pool        *database.Pool
	Router      *gin.Engine
	Files       fileapi.Provider
	stopCleanup context.CancelFunc
	cleanupDone chan struct{}
	closeOnce   sync.Once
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
	root := cfg.FileStorageRoot
	if root == "" {
		root = filepath.Join(filepath.Dir(cfg.DatabasePath), "files")
	}
	storage, err := filelocalstorage.New(root)
	if err != nil {
		_ = pool.Close()
		return nil, err
	}
	files, err := fileservice.New(pool, filesqlite.NewRepository(pool), storage, fileservice.Config{ByteLimit: cfg.FileByteLimit, MaxLifetime: cfg.FileMaxLifetime})
	if err != nil {
		_ = pool.Close()
		return nil, err
	}

	if err := files.Cleanup(ctx); err != nil {
		slog.Error("cleanup file storage at startup", "error", err)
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

	notesService := notessvc.New(notessqlite.NewRepository(pool))

	productService := productsvc.New(productsqlite.NewRepository(pool))
	orderService := ordersvc.New(ordersqlite.NewRepository(pool), productpublic.NewReader(productService), pool)

	r := httpx.NewRouter()
	httpx.ServeWeb(r, cfg.WebRoot)
	apidocs.Register(r)

	r.GET("/healthz", health)
	fileHandler := storage.Handler(files, time.Now)
	r.PUT("/media/upload/:id", gin.WrapH(fileHandler))
	r.GET("/media/public/:id", gin.WrapH(fileHandler))
	r.HEAD("/media/public/:id", gin.WrapH(fileHandler))
	r.GET("/media/private/:id", gin.WrapH(fileHandler))
	r.HEAD("/media/private/:id", gin.WrapH(fileHandler))

	api := r.Group("/api/v1")
	authhttp.NewHandler(authService).RegisterRoutes(api.Group("/auth"))

	protected := api.Group("")
	protected.Use(middleware.Authenticate(cfg.Auth.JWTSecret, cfg.APIKey))

	noteshttp.NewHandler(notesService).RegisterRoutes(protected.Group("/notes"))

	producthttp.NewHandler(productService).RegisterRoutes(protected.Group("/products"))
	orderhttp.NewHandler(orderService).RegisterRoutes(protected.Group("/orders"))

	cleanupCtx, cancelCleanup := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-cleanupCtx.Done():
				return
			case <-ticker.C:
				if err := files.Cleanup(cleanupCtx); err != nil {
					slog.Error("cleanup file storage", "error", err)
				}
			}
		}
	}()
	return &App{Pool: pool, Router: r, Files: files, stopCleanup: cancelCleanup, cleanupDone: done}, nil
}

func (a *App) Close() {
	a.closeOnce.Do(func() {
		if a.stopCleanup != nil {
			a.stopCleanup()
			<-a.cleanupDone
		}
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
