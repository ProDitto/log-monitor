package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log-monitoring/internal/domain"
)

type postgresLogRepository struct {
	db *pgxpool.Pool
}

func NewPostgresLogRepository(db *pgxpool.Pool) domain.LogRepository {
	return &postgresLogRepository{db: db}
}

func (r *postgresLogRepository) StoreBatch(ctx context.Context, logs []*domain.Log) error {
	if len(logs) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, log := range logs {
		batch.Queue(`
			INSERT INTO logs (id, tenant_id, timestamp, severity, message, fields)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, log.ID, log.TenantID, log.Timestamp, log.Severity, log.Message, log.Fields)
	}

	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(logs); i++ {
		_, err := br.Exec()
		if err != nil {
			// In a real scenario, you might want more granular error handling,
			// like identifying which logs failed and why.
			return err
		}
	}

	return nil
}

func (r *postgresLogRepository) Search(ctx context.Context, tenantID uuid.UUID, query string, start, end time.Time, limit int, cursor string) ([]*domain.Log, string, error) {
	return nil, "", errors.New("not implemented")
}

