package domain

import (
	"time"

	"github.com/google/uuid"
)

// S3ChunkMetadata stores information about a compressed log chunk in S3.
type S3ChunkMetadata struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	S3Key       string    `json:"s3_key"`
	StartTS     time.Time `json:"start_ts"`
	EndTS       time.Time `json:"end_ts"`
	RecordCount int64     `json:"record_count"`
	BloomFilter []byte    `json:"-"` // Bloom filter for efficient keyword checks
	CreatedAt   time.Time `json:"created_at"`
}

