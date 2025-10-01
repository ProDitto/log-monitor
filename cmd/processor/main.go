package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
	"log-monitoring/internal/domain"
	"log-monitoring/internal/infrastructure/database"
	kafkaInfra "log-monitoring/internal/infrastructure/kafka"
	"log-monitoring/internal/infrastructure/repository"
	"log-monitoring/pkg/config"
)

const batchSize = 100
const batchTimeout = 5 * time.Second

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

	logRepo := repository.NewPostgresLogRepository(dbPool)
	consumer := kafkaInfra.NewConsumer(cfg.KafkaBrokers, cfg.KafkaLogsTopic, cfg.KafkaConsumerGroup)

	var wg sync.WaitGroup
	logChan := make(chan *domain.Log, batchSize)

	// Start the batch processor goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		processLogBatches(ctx, logRepo, logChan)
	}()

	// Start the Kafka consumer
	handler := func(ctx context.Context, msg kafka.Message) error {
		var logEntry domain.Log
		if err := json.Unmarshal(msg.Value, &logEntry); err != nil {
			slog.Error("failed to unmarshal log message from Kafka", "error", err, "offset", msg.Offset)
			// This is a malformed message, treat as DLQ.
			// For now, we just log and move on.
			return nil // Return nil to commit and not re-process.
		}
		logChan <- &logEntry
		return nil
	}

	consumer.Start(ctx, handler)

	<-ctx.Done()
	slog.Info("shutting down processor")

	// Signal consumer to stop and wait for it
	consumer.Close()

	// Close the log channel to signal the batch processor to finish
	close(logChan)

	// Wait for the batch processor to finish processing remaining logs
	wg.Wait()

	slog.Info("processor shutdown complete")
}

func processLogBatches(ctx context.Context, logRepo domain.LogRepository, logChan <-chan *domain.Log) {
	ticker := time.NewTicker(batchTimeout)
	defer ticker.Stop()

	batch := make([]*domain.Log, 0, batchSize)

	for {
		select {
		case log, ok := <-logChan:
			if !ok {
				// Channel closed, process final batch and exit
				if len(batch) > 0 {
					if err := logRepo.StoreBatch(context.Background(), batch); err != nil {
						slog.Error("failed to store final log batch", "error", err)
					}
					slog.Info("stored final log batch", "count", len(batch))
				}
				return
			}

			batch = append(batch, log)
			if len(batch) >= batchSize {
				if err := logRepo.StoreBatch(ctx, batch); err != nil {
					slog.Error("failed to store log batch", "error", err)
					// In a real system, handle failed batches (retry, DLQ)
				} else {
					slog.Info("stored log batch", "count", len(batch))
				}
				batch = make([]*domain.Log, 0, batchSize) // Reset batch
			}
		case <-ticker.C:
			// Time's up, process whatever is in the batch
			if len(batch) > 0 {
				if err := logRepo.StoreBatch(ctx, batch); err != nil {
					slog.Error("failed to store log batch on timeout", "error", err)
				} else {
					slog.Info("stored log batch on timeout", "count", len(batch))
				}
				batch = make([]*domain.Log, 0, batchSize) // Reset batch
			}
		case <-ctx.Done():
			slog.Info("context cancelled, stopping batch processor")
			return
		}
	}
}

