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
	"log-monitoring/internal/infrastructure/redis"
	"log-monitoring/internal/infrastructure/repository"
	"log-monitoring/internal/infrastructure/s3"
	"log-monitoring/pkg/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize database
	dbPool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Initialize Redis
	redisClient, err := redis.NewClient(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("Failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize S3 client
	s3Client, err := s3.NewClient(ctx, "log-monitoring-cold-storage") // TODO: Get bucket from config
	if err != nil {
		slog.Error("Failed to create S3 client", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(dbPool)
	logRepo := repository.NewPostgresLogRepository(dbPool)
	s3ChunkRepo := repository.NewPostgresS3ChunkRepository(dbPool)

	// Initialize infrastructure services
	kafkaProducer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaLogsTopic)
	defer kafkaProducer.Close()
	tailingBroker := redis.NewTailingBroker(redisClient)

	// Initialize application services (use cases)
	authService := app.NewAuthService(userRepo, cfg.JWTSecret)
	ingestionService := app.NewIngestionService(kafkaProducer, tailingBroker)
	searchService := app.NewSearchService(logRepo, s3ChunkRepo, s3Client)
	tailService := app.NewTailService(tailingBroker)

	// Initialize HTTP handlers
	authHandler := handler.NewAuthHandler(authService)
	webHandler := handler.NewWebHandler()
	ingestHandler := handler.NewIngestHandler(ingestionService)
	searchHandler := handler.NewSearchHandler(searchService)
	tailHandler := handler.NewTailHandler(tailService)

	// Create router
	router := api.NewRouter(authHandler, webHandler, ingestHandler, searchHandler, tailHandler, cfg.JWTSecret)

	// Start server
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		slog.Info("Starting server", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()
	stop()
	slog.Info("Shutting down server gracefully")

	// Shutdown server with a timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server shutdown failed", "error", err)
	}
}
