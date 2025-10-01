package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log-monitoring/internal/api/middleware"
	"log-monitoring/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

type MockIngestionUseCase struct {
	IngestBatchFunc func(ctx context.Context, tenantID uuid.UUID, logs []app.IngestRequest) (int, int, error)
}

func (m *MockIngestionUseCase) IngestBatch(ctx context.Context, tenantID uuid.UUID, logs []app.IngestRequest) (int, int, error) {
	return m.IngestBatchFunc(ctx, tenantID, logs)
}

func TestIngestHandler_Ingest(t *testing.T) {
	tenantID := uuid.New()

	t.Run("successful ingestion", func(t *testing.T) {
		mockUseCase := &MockIngestionUseCase{
			IngestBatchFunc: func(ctx context.Context, id uuid.UUID, logs []app.IngestRequest) (int, int, error) {
				if id != tenantID {
					t.Errorf("unexpected tenantID: got %v, want %v", id, tenantID)
				}
				return 1, 0, nil
			},
		}
		handler := NewIngestHandler(mockUseCase)

		ingestReq := BulkIngestRequest{
			Logs: []app.IngestRequest{
				{Timestamp: time.Now(), Message: "test log"},
			},
		}
		body, _ := json.Marshal(ingestReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/bulk", bytes.NewReader(body))

		// Add tenantID to context, simulating auth middleware
		ctx := context.WithValue(req.Context(), middleware.TenantIDKey, tenantID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.Ingest(rr, req)

		if rr.Code != http.StatusAccepted {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusAccepted)
		}

		var resp BulkIngestResponse
		if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
			t.Fatalf("could not decode response: %v", err)
		}
		if resp.Accepted != 1 || resp.Rejected != 0 {
			t.Errorf("handler returned unexpected counts: got accepted=%d, rejected=%d", resp.Accepted, resp.Rejected)
		}
	})

	t.Run("batch too large", func(t *testing.T) {
		handler := NewIngestHandler(&MockIngestionUseCase{})
		logs := make([]app.IngestRequest, 21)
		ingestReq := BulkIngestRequest{Logs: logs}
		body, _ := json.Marshal(ingestReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/bulk", bytes.NewReader(body))
		ctx := context.WithValue(req.Context(), middleware.TenantIDKey, tenantID)
		req = req.WithContext(ctx)

		rr := httptest.NewRecorder()
		handler.Ingest(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusBadRequest)
		}
	})

	t.Run("no tenant id in context", func(t *testing.T) {
		handler := NewIngestHandler(&MockIngestionUseCase{})
		ingestReq := BulkIngestRequest{Logs: []app.IngestRequest{{Message: "test"}}}
		body, _ := json.Marshal(ingestReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/bulk", bytes.NewReader(body))

		rr := httptest.NewRecorder()
		handler.Ingest(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusUnauthorized)
		}
	})
}

