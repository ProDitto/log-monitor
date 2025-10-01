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
	"log-monitoring/pkg/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	dbPool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Initialize Repositories
	userRepo := repository.NewPostgresUserRepository(dbPool)

	// Initialize Kafka Producer
	ingestionProducer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaLogsTopic)
	defer ingestionProducer.Close()

	// Initialize Services (Use Cases)
	authService := app.NewAuthService(userRepo, cfg.JWTSecret)
	ingestionService := app.NewIngestionService(ingestionProducer)

	// Initialize Handlers
	authHandler := handler.NewAuthHandler(authService)
	webHandler := handler.NewWebHandler()
	ingestHandler := handler.NewIngestHandler(ingestionService)

	// Initialize Router
	router := api.NewRouter(authHandler, webHandler, ingestHandler, cfg.JWTSecret)

	// Start HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		slog.Info("server starting", "port", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", "error", err)
			stop()
		}
	}()

	// Graceful Shutdown
	<-ctx.Done()
	slog.Info("shutting down server gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	} else {
		slog.Info("server shutdown complete")
	}
}

