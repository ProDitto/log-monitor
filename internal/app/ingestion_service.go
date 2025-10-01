package app

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"log-monitoring/internal/domain"
)

type IngestionProducer interface {
	Publish(ctx context.Context, messages ...kafka.Message) error
}

type ingestionService struct {
	producer IngestionProducer
}

func NewIngestionService(producer IngestionProducer) IngestionUseCase {
	return &ingestionService{
		producer: producer,
	}
}

func (s *ingestionService) IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []IngestRequest) (int, int, error) {
	if len(logs) == 0 {
		return 0, 0, nil
	}

	kafkaMessages := make([]kafka.Message, 0, len(logs))
	acceptedCount := 0
	rejectedCount := 0

	for _, reqLog := range logs {
		// Basic validation
		if reqLog.Message == "" || reqLog.Timestamp.IsZero() {
			rejectedCount++
			continue
		}

		fieldsJSON, err := json.Marshal(reqLog.Fields)
		if err != nil {
			// This should ideally not happen if fields is a valid map
			slog.WarnContext(ctx, "Failed to marshal log fields", "error", err, "tenant_id", tenantID.String())
			rejectedCount++
			continue
		}

		logEntry := domain.Log{
			ID:        uuid.New(),
			TenantID:  tenantID,
			Timestamp: reqLog.Timestamp,
			Severity:  reqLog.Severity,
			Message:   reqLog.Message,
			Fields:    fieldsJSON,
		}

		logBytes, err := json.Marshal(logEntry)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to marshal log entry for Kafka", "error", err, "log_id", logEntry.ID.String())
			rejectedCount++
			continue
		}

		kafkaMessages = append(kafkaMessages, kafka.Message{
			Key:   []byte(tenantID.String()),
			Value: logBytes,
		})
		acceptedCount++
	}

	if len(kafkaMessages) > 0 {
		err := s.producer.Publish(ctx, kafkaMessages...)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to publish messages to Kafka", "error", err)
			// If publishing fails, all accepted messages are now effectively rejected.
			return 0, acceptedCount + rejectedCount, err
		}
	}

	return acceptedCount, rejectedCount, nil
}

