package app

import (
	"context"
	"log-monitoring/internal/domain"
	"time"

	"github.com/google/uuid"
)

// AuthUseCase defines the contract for authentication operations.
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

// IngestionUseCase defines the contract for log ingestion operations.
type IngestionUseCase interface {
	IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []IngestRequest) (accepted int, rejected int, err error)
}

// SearchParams defines the parameters for a log search query.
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
	Logs       []*domain.Log `json:"logs"`
	NextCursor string        `json:"next_cursor,omitempty"`
}

// SearchUseCase defines the contract for searching logs.
type SearchUseCase interface {
	Search(ctx context.Context, params SearchParams) (*SearchResult, error)
}

