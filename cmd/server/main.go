package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"log-monitoring/internal/api"
	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/app"
	"log-monitoring/internal/infrastructure/database"
	"log-monitoring/internal/infrastructure/kafka"
	"log-monitoring/internal/infrastructure/repository"
	"log-monitoring/internal/infrastructure/s3"
	"log-monitoring/pkg/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Init DB
	dbPool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Init S3 Client
	s3Client, err := s3.NewClient(ctx, "log-monitoring-cold-storage") // Bucket name from config in a real app
	if err != nil {
		slog.Error("failed to create s3 client", "error", err)
		os.Exit(1)
	}

	// Init Repositories
	userRepo := repository.NewPostgresUserRepository(dbPool)
	logRepo := repository.NewPostgresLogRepository(dbPool)
	s3ChunkRepo := repository.NewPostgresS3ChunkRepository(dbPool)

	// Init Kafka Producer
	producer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaLogsTopic)
	defer producer.Close()

	// Init Services (Use Cases)
	authService := app.NewAuthService(userRepo, cfg.JWTSecret)
	ingestionService := app.NewIngestionService(producer)
	searchService := app.NewSearchService(logRepo, s3ChunkRepo, s3Client)

	// Init Handlers
	authHandler := handler.NewAuthHandler(authService)
	webHandler := handler.NewWebHandler()
	ingestHandler := handler.NewIngestHandler(ingestionService)
	searchHandler := handler.NewSearchHandler(searchService)

	// Init Router
	router := api.NewRouter(authHandler, webHandler, ingestHandler, searchHandler, cfg.JWTSecret)

	// Start Server
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		slog.Info("starting server", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful Shutdown
	<-ctx.Done()
	slog.Info("shutting down server gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	}
}
