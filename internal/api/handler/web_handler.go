package handler

import (
	"html/template"
	"log/slog"
	"net/http"
)

// WebHandler serves general web pages like the dashboard/search page.
type WebHandler struct {
	templates *template.Template
}

// NewWebHandler creates a new WebHandler, parsing required templates.
func NewWebHandler() *WebHandler {
	// Panics on error, which is acceptable at startup.
	templates := template.Must(template.ParseFiles(
		"web/templates/search.html",
		"web/templates/base.html",
	))
	return &WebHandler{
		templates: templates,
	}
}

// ShowSearchPage renders the main log search page.
func (h *WebHandler) ShowSearchPage(w http.ResponseWriter, r *http.Request) {
	err := h.templates.ExecuteTemplate(w, "base.html", nil)
	if err != nil {
		slog.Error("failed to render search page template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

