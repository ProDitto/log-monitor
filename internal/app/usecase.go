package app

import (
	"context"
	"time"

	"log-monitoring/internal/domain"

	"github.com/google/uuid"
)

// AuthUseCase defines the contract for authentication operations.
type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, error)
}

// IngestionUseCase defines the contract for log ingestion operations.
type IngestionUseCase interface {
	IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []IngestRequest) (accepted int, rejected int, err error)
}

// SearchUseCase defines the contract for searching logs.
type SearchUseCase interface {
	Search(ctx context.Context, params SearchParams) (*SearchResult, error)
}

// TailUseCase defines the contract for real-time log tailing.
type TailUseCase interface {
	Tail(ctx context.Context, tenantID uuid.UUID, filters map[string]string) (<-chan *domain.Log, error)
}

// TailingPublisher defines the contract for publishing logs to a real-time channel.
type TailingPublisher interface {
	Publish(ctx context.Context, tenantID uuid.UUID, log *domain.Log) error
}

// TailingSubscriber defines the contract for subscribing to a real-time log channel.
type TailingSubscriber interface {
	Subscribe(ctx context.Context, tenantID uuid.UUID) (<-chan *domain.Log, error)
}

// IngestRequest represents a single log entry submitted for ingestion.
type IngestRequest struct {
	Timestamp time.Time              `json:"timestamp"`
	Severity  string                 `json:"severity"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields"`
}

// SearchParams defines the parameters required for a log search query.
type SearchParams struct {
	TenantID uuid.UUID
	Query    string
	Start    time.Time
	End      time.Time
	Limit    int
	Cursor   string
}

// SearchResult holds the results of a log search query.
type SearchResult struct {
	Logs       []*domain.Log `json:"Logs"`
	NextCursor string        `json:"NextCursor,omitempty"`
}

