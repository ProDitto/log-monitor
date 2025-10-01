package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"log-monitoring/internal/api/middleware"
	"log-monitoring/internal/app"

	"github.comcom/google/uuid"
)

type TailHandler struct {
	tailUseCase app.TailUseCase
}

func NewTailHandler(tailUseCase app.TailUseCase) *TailHandler {
	return &TailHandler{
		tailUseCase: tailUseCase,
	}
}

func (h *TailHandler) Tail(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := r.Context().Value(middleware.TenantIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Unauthorized: Tenant ID not found in context", http.StatusUnauthorized)
		return
	}

	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return
	}

	// TODO: Parse filters from request query params
	filters := make(map[string]string)

	logChannel, err := h.tailUseCase.Tail(r.Context(), tenantID, filters)
	if err != nil {
		slog.Error("Failed to start tailing", "error", err, "tenant_id", tenantID.String())
		http.Error(w, "Failed to start tailing", http.StatusInternalServerError)
		return
	}

	slog.Info("Client connected for tailing", "tenant_id", tenantID.String())

	// Listen for client disconnect
	ctx := r.Context()
	go func() {
		<-ctx.Done()
		slog.Info("Client disconnected from tailing", "tenant_id", tenantID.String())
	}()

	for {
		select {
		case <-ctx.Done():
			return // Client disconnected
		case log, ok := <-logChannel:
			if !ok {
				return // Channel closed
			}

			// TODO: Apply server-side filtering based on `filters`

			logBytes, err := json.Marshal(log)
			if err != nil {
				slog.Warn("Failed to marshal log for SSE", "error", err, "log_id", log.ID.String())
				continue
			}

			// Format as SSE message
			fmt.Fprintf(w, "data: %s\n\n", logBytes)
			flusher.Flush()
		}
	}
}

