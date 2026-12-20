package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-job-queue/internal/config"
	"go-job-queue/internal/handler"
	"go-job-queue/internal/platform/cache"
	"go-job-queue/internal/platform/database"
	appLogger "go-job-queue/internal/platform/logger"
	"go-job-queue/internal/repository/postgres"
	"go-job-queue/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("application failed: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := appLogger.New(cfg.AppEnv)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	pool, err := database.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	redisClient, err := cache.NewRedis(
		ctx,
		cfg.RedisAddr,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		return err
	}
	defer redisClient.Close()

	// Health handlers
	health := handler.NewHealthHandler(
		handler.DependencyCheck{
			Name: "postgres",
			Ping: pool.Ping,
		},
		handler.DependencyCheck{
			Name: "redis",
			Ping: func(ctx context.Context) error {
				return redisClient.Ping(ctx).Err()
			},
		},
	)

	// Milestone 2: Job management components
	jobRepository := postgres.NewJobRepository(pool)

	jobService := service.NewJobService(
		jobRepository,
		cfg.JobDefaultMaxAttempts,
	)

	jobHandler := handler.NewJobHandler(jobService)

	// HTTP routes
	mux := http.NewServeMux()

	// Health routes
	mux.HandleFunc("GET /health/live", health.Live)
	mux.HandleFunc("GET /health/ready", health.Ready)

	// Job management routes
	mux.HandleFunc("POST /api/v1/jobs", jobHandler.Create)
	mux.HandleFunc("GET /api/v1/jobs", jobHandler.List)
	mux.HandleFunc("GET /api/v1/jobs/{id}", jobHandler.GetByID)
	mux.HandleFunc("GET /api/v1/queues", jobHandler.ListQueues)

	server := &http.Server{
		Addr:              ":" + cfg.APIPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info(
			"API server starting",
			slog.String("port", cfg.APIPort),
			slog.String("environment", cfg.AppEnv),
		)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	select {
	case err := <-serverErrors:
		return err

	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error(
			"graceful shutdown failed",
			slog.Any("error", err),
		)
		return err
	}

	logger.Info("API server stopped gracefully")
	return nil
}
