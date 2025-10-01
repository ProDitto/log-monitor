package api

import (
	"net/http"

	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/api/middleware"
)

func NewRouter(
	authHandler *handler.AuthHandler,
	webHandler *handler.WebHandler,
	ingestHandler *handler.IngestHandler,
	searchHandler *handler.SearchHandler, // Add search handler
	jwtSecret string,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	fileServer := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Public routes
	mux.HandleFunc("GET /login", authHandler.ShowLoginPage)
	mux.HandleFunc("POST /api/v1/login", authHandler.Login)

	// Protected routes
	authMiddleware := middleware.AuthMiddleware(jwtSecret)
	mux.Handle("GET /search", authMiddleware(http.HandlerFunc(webHandler.ShowSearchPage)))
	mux.Handle("POST /v1/ingest/bulk", authMiddleware(http.HandlerFunc(ingestHandler.Ingest)))
	mux.Handle("GET /v1/search", authMiddleware(http.HandlerFunc(searchHandler.Search))) // Add search route

	// Root redirect
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	return mux
}

