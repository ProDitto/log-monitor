package handler

import (
	"encoding/json"
	"log-monitoring/internal/api/middleware"
	"log-monitoring/internal/app"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type SearchHandler struct {
	searchUseCase app.SearchUseCase
}

func NewSearchHandler(searchUseCase app.SearchUseCase) *SearchHandler {
	return &SearchHandler{searchUseCase: searchUseCase}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := r.Context().Value(middleware.TenantIDKey).(uuid.UUID)
	if !ok {
		http.Error(w, "Unauthorized: Tenant ID missing", http.StatusUnauthorized)
		return
	}

	q := r.URL.Query()
	startTime, err := time.Parse(time.RFC3339, q.Get("start"))
	if err != nil {
		http.Error(w, "Invalid start time format", http.StatusBadRequest)
		return
	}
	endTime, err := time.Parse(time.RFC3339, q.Get("end"))
	if err != nil {
		http.Error(w, "Invalid end time format", http.StatusBadRequest)
		return
	}
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit <= 0 {
		limit = 100
	}

	params := app.SearchParams{
		TenantID: tenantID,
		Query:    q.Get("query"),
		Start:    startTime,
		End:      endTime,
		Limit:    limit,
		Cursor:   q.Get("cursor"),
	}

	result, err := h.searchUseCase.Search(r.Context(), params)
	if err != nil {
		http.Error(w, "Failed to search logs", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

