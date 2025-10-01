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
	searchHandler *handler.SearchHandler,
	tailHandler *handler.TailHandler,
	jwtSecret string,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Public routes
	mux.HandleFunc("GET /login", authHandler.ShowLoginPage)
	mux.HandleFunc("POST /api/v1/login", authHandler.Login)

	// Protected routes
	authMW := middleware.AuthMiddleware(jwtSecret)

	mux.Handle("GET /search", authMW(http.HandlerFunc(webHandler.ShowSearchPage)))
	mux.Handle("POST /api/v1/ingest/bulk", authMW(http.HandlerFunc(ingestHandler.Ingest)))
	mux.Handle("GET /api/v1/search", authMW(http.HandlerFunc(searchHandler.Search)))
	mux.Handle("GET /api/v1/tail", authMW(http.HandlerFunc(tailHandler.Tail)))

	// Root redirect
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
		} else {
			// Handle 404 for other paths if needed, or let the default ServeMux handle it.
			http.NotFound(w, r)
		}
	})

	return mux
}

