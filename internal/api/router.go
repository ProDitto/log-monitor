package api

import (
	"net/http"

	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/api/middleware"
)

// NewRouter configures and returns the main application router.
func NewRouter(
	authHandler *handler.AuthHandler,
	webHandler *handler.WebHandler,
	ingestHandler *handler.IngestHandler,
	jwtSecret string,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	fileServer := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Public routes
	mux.HandleFunc("GET /login", authHandler.ShowLoginPage)
	mux.HandleFunc("POST /api/v1/login", authHandler.Login)

	// Protected routes
	authMW := middleware.AuthMiddleware(jwtSecret)

	mux.Handle("GET /search", authMW(http.HandlerFunc(webHandler.ShowSearchPage)))
	mux.Handle("POST /v1/ingest/bulk", authMW(http.HandlerFunc(ingestHandler.Ingest)))

	// Root redirect
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
		} else {
			http.NotFound(w, r)
		}
	})

	return mux
}

