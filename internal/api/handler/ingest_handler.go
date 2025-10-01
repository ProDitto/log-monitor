package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
	"log-monitoring/internal/api/middleware"
	"log-monitoring/internal/app"
)

type IngestHandler struct {
	ingestionUseCase app.IngestionUseCase
}

func NewIngestHandler(ingestionUseCase app.IngestionUseCase) *IngestHandler {
	return &IngestHandler{
		ingestionUseCase: ingestionUseCase,
	}
}

type BulkIngestRequest struct {
	Logs []app.IngestRequest `json:"logs"`
}

type BulkIngestResponse struct {
	Accepted int `json:"accepted"`
	Rejected int `json:"rejected"`
}

func (h *IngestHandler) Ingest(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tenantID, ok := ctx.Value(middleware.TenantIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Tenant ID not found in context", http.StatusUnauthorized)
		return
	}

	var req BulkIngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Logs) > 20 {
		http.Error(w, "Batch size exceeds maximum of 20 logs", http.StatusBadRequest)
		return
	}

	accepted, rejected, err := h.ingestionUseCase.IngestBatch(ctx, tenantID, req.Logs)
	if err != nil {
		slog.ErrorContext(ctx, "Ingestion failed", "error", err, "tenant_id", tenantID.String())
		http.Error(w, "Internal server error during ingestion", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(BulkIngestResponse{
		Accepted: accepted,
		Rejected: rejected,
	})
}

