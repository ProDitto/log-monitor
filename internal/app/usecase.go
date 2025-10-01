package app

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// AuthUseCase defines the contract for authentication business logic.
type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, error)
}

// IngestRequest represents a single log entry for ingestion.
type IngestRequest struct {
	Timestamp time.Time              `json:"timestamp"`
	Severity  string                 `json:"severity"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
}

// IngestionUseCase defines the contract for log ingestion business logic.
type IngestionUseCase interface {
	IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []IngestRequest) (accepted int, rejected int, err error)
}

