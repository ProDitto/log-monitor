package repository

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log-monitoring/internal/domain"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
			return err
		}
	}

	return nil
}

func (r *postgresLogRepository) Search(ctx context.Context, tenantID uuid.UUID, query string, start, end time.Time, limit int, cursor string) ([]*domain.Log, string, error) {
	var args []interface{}
	args = append(args, tenantID, start, end, fmt.Sprintf("%%%s%%", query), limit+1)

	sqlQuery := `
        SELECT id, tenant_id, timestamp, severity, message, fields
        FROM logs
        WHERE tenant_id = $1 AND timestamp BETWEEN $2 AND $3 AND message ILIKE $4
    `

	if cursor != "" {
		cursorTime, cursorID, err := decodeCursor(cursor)
		if err != nil {
			return nil, "", fmt.Errorf("invalid cursor: %w", err)
		}
		sqlQuery += " AND (timestamp, id) < ($6, $7)"
		args = append(args, cursorTime, cursorID)
	}

	sqlQuery += " ORDER BY timestamp DESC, id DESC LIMIT $5"

	rows, err := r.db.Query(ctx, sqlQuery, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var logs []*domain.Log
	for rows.Next() {
		var log domain.Log
		if err := rows.Scan(&log.ID, &log.TenantID, &log.Timestamp, &log.Severity, &log.Message, &log.Fields); err != nil {
			return nil, "", err
		}
		logs = append(logs, &log)
	}

	var nextCursor string
	if len(logs) > limit {
		nextCursor = encodeCursor(logs[limit-1].Timestamp, logs[limit-1].ID)
		logs = logs[:limit]
	}

	return logs, nextCursor, nil
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s,%s", t.Format(time.RFC3339Nano), id.String())))
}

func decodeCursor(cursor string) (time.Time, uuid.UUID, error) {
	decoded, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}

	parts := strings.Split(string(decoded), ",")
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, errors.New("invalid cursor format")
	}

	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}

	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, err
	}

	return t, id, nil
}

