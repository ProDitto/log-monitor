package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"log-monitoring/internal/domain"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

// IngestionProducer defines the contract for publishing Kafka messages.
type IngestionProducer interface {
	Publish(ctx context.Context, messages ...kafka.Message) error
}

type ingestionService struct {
	producer      IngestionProducer
	tailPublisher TailingPublisher
}

// NewIngestionService creates a new ingestion service.
func NewIngestionService(producer IngestionProducer, tailPublisher TailingPublisher) IngestionUseCase {
	return &ingestionService{
		producer:      producer,
		tailPublisher: tailPublisher,
	}
}

// IngestBatch processes a batch of logs, validates them, and publishes them to Kafka.
func (s *ingestionService) IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []IngestRequest) (int, int, error) {
	var acceptedCount, rejectedCount int
	kafkaMessages := make([]kafka.Message, 0, len(logs))
	acceptedLogs := make([]*domain.Log, 0, len(logs))

	for _, req := range logs {
		if req.Message == "" || req.Timestamp.IsZero() {
			rejectedCount++
			continue
		}

		fieldsJSON, err := json.Marshal(req.Fields)
		if err != nil {
			slog.Warn("Failed to marshal log fields", "error", err, "tenant_id", tenantID.String())
			rejectedCount++
			continue
		}

		logEntry := &domain.Log{
			ID:        uuid.New(),
			TenantID:  tenantID,
			Timestamp: req.Timestamp,
			Severity:  req.Severity,
			Message:   req.Message,
			Fields:    fieldsJSON,
		}

		logBytes, err := json.Marshal(logEntry)
		if err != nil {
			slog.Warn("Failed to marshal log entry for Kafka", "error", err, "tenant_id", tenantID.String())
			rejectedCount++
			continue
		}

		kafkaMessages = append(kafkaMessages, kafka.Message{
			Key:   []byte(tenantID.String()),
			Value: logBytes,
		})
		acceptedLogs = append(acceptedLogs, logEntry)
		acceptedCount++
	}

	if len(kafkaMessages) == 0 {
		return acceptedCount, rejectedCount, nil
	}

	if err := s.producer.Publish(ctx, kafkaMessages...); err != nil {
		return 0, len(logs), fmt.Errorf("failed to publish messages to kafka: %w", err)
	}

	// Publish to tailing service after successful Kafka publish
	if s.tailPublisher != nil {
		for _, logEntry := range acceptedLogs {
			if err := s.tailPublisher.Publish(ctx, tenantID, logEntry); err != nil {
				// Log the error but don't fail the whole batch, as tailing is secondary
				slog.Warn("Failed to publish log to tailing service", "error", err, "log_id", logEntry.ID.String())
			}
		}
	}

	return acceptedCount, rejectedCount, nil
}

