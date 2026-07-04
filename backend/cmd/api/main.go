package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	adapterhttp "github.com/aryan/notion/internal/adapter/http"
	"github.com/aryan/notion/internal/adapter/http/handler"
	"github.com/aryan/notion/internal/adapter/postgres"
	"github.com/aryan/notion/internal/adapter/storage"
	"github.com/aryan/notion/internal/config"
	"github.com/aryan/notion/internal/service"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	var logHandler slog.Handler
	if cfg.IsProd {
		logHandler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		logHandler = slog.NewTextHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(logHandler))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("connected to postgres")

	if err := config.RunMigrations(cfg.DatabaseURL); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations up to date")

	// Object storage (MinIO locally, S3 in prod — same S3 API)
	fileStorage, err := storage.NewMinIOStorage(ctx, cfg.Storage)
	if err != nil {
		slog.Error("failed to connect to object storage", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to object storage", "bucket", cfg.Storage.Bucket)

	// --- Manual Dependency Injection ---
	// Repos
	userRepo      := postgres.NewUserRepo(pool)
	workspaceRepo := postgres.NewWorkspaceRepo(pool)
	pageRepo      := postgres.NewPageRepo(pool)
	blockRepo     := postgres.NewBlockRepo(pool)

	// Services
	authSvc      := service.NewAuthService(userRepo, cfg.JWT.Secret, cfg.JWT.ExpiryHours)
	workspaceSvc := service.NewWorkspaceService(workspaceRepo)
	pageSvc      := service.NewPageService(pageRepo)
	blockSvc     := service.NewBlockService(blockRepo, pageRepo)
	fileSvc      := service.NewFileService(fileStorage)

	// Handlers
	healthHandler    := handler.NewHealthHandler()
	authHandler      := handler.NewAuthHandler(authSvc)
	workspaceHandler := handler.NewWorkspaceHandler(workspaceSvc)
	pageHandler      := handler.NewPageHandler(pageSvc, blockSvc)
	blockHandler     := handler.NewBlockHandler(blockSvc)
	uploadHandler    := handler.NewUploadHandler(fileSvc)

	router := adapterhttp.NewRouter(
		healthHandler, authHandler, workspaceHandler,
		pageHandler, blockHandler, uploadHandler,
		cfg.JWT.Secret,
	)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server starting", "port", cfg.Port, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErr <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		slog.Error("server error", "error", err)
		os.Exit(1)
	case sig := <-quit:
		slog.Info("shutdown signal received", "signal", sig)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped cleanly")
}
