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

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"log-monitoring/internal/api"
	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/app"
	"log-monitoring/internal/infrastructure/database"
	"log-monitoring/internal/infrastructure/kafka"
	"log-monitoring/internal/infrastructure/redis"
	"log-monitoring/internal/infrastructure/repository"
	"log-monitoring/internal/infrastructure/s3"
	"log-monitoring/pkg/config"
	"log-monitoring/pkg/observability"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Init Observability
	shutdownTracer, err := observability.InitTracerProvider(ctx, "log-server", cfg.OtelExporterOtlpEndpoint)
	if err != nil {
		slog.Error("failed to initialize tracer provider", "error", err)
		os.Exit(1)
	}
	defer shutdownTracer()

	metrics := observability.NewMetrics("log_server")
	go startMetricsServer(metrics)

	// Init Infrastructure
	dbPool, err := database.NewDBPool(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	redisClient, err := redis.NewClient(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect to redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	s3Client, err := s3.NewClient(ctx, "your-s3-bucket-name") // TODO: configure bucket name
	if err != nil {
		slog.Error("failed to create s3 client", "error", err)
		os.Exit(1)
	}

	// Init Repositories
	userRepo := repository.NewPostgresUserRepository(dbPool)
	logRepo := repository.NewPostgresLogRepository(dbPool)
	s3ChunkRepo := repository.NewPostgresS3ChunkRepository(dbPool)

	// Init Kafka Producer & Tailing Broker
	kafkaProducer := kafka.NewProducer(cfg.KafkaBrokers, cfg.KafkaLogsTopic)
	defer kafkaProducer.Close()
	tailingBroker := redis.NewTailingBroker(redisClient)

	// Init Application Services (Use Cases)
	authService := app.NewAuthService(userRepo, cfg.JWTSecret)
	ingestionService := app.NewIngestionService(kafkaProducer, tailingBroker)
	searchService := app.NewSearchService(logRepo, s3ChunkRepo, s3Client)
	tailService := app.NewTailService(tailingBroker)

	// Init HTTP Handlers
	authHandler := handler.NewAuthHandler(authService)
	webHandler := handler.NewWebHandler()
	ingestHandler := handler.NewIngestHandler(ingestionService)
	searchHandler := handler.NewSearchHandler(searchService)
	tailHandler := handler.NewTailHandler(tailService)

	// Init Router
	router := api.NewRouter(authHandler, webHandler, ingestHandler, searchHandler, tailHandler, cfg.JWTSecret, redisClient, metrics)

	// Start Server
	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	go func() {
		slog.Info("server starting", "port", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start", "error", err)
			cancel()
		}
	}()

	<-ctx.Done()

	slog.Info("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	}

	slog.Info("server stopped gracefully")
}

func startMetricsServer(metrics *observability.Metrics) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(metrics.Registry, promhttp.HandlerOpts{}))
	metricsServer := &http.Server{
		Addr:    ":9090",
		Handler: mux,
	}
	slog.Info("metrics server starting", "port", 9090)
	if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("metrics server failed", "error", err)
	}
}

