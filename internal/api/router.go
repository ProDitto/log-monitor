package api

import (
	"net/http"

	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/api/middleware"
)

// NewRouter configures and returns the main application router.
func NewRouter(authHandler *handler.AuthHandler, webHandler *handler.WebHandler, jwtSecret string) *http.ServeMux {
	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Public routes
	mux.HandleFunc("GET /login", authHandler.ShowLoginPage)
	mux.HandleFunc("POST /api/v1/login", authHandler.Login)

	// Protected routes
	authMW := middleware.AuthMiddleware(jwtSecret)
	mux.Handle("GET /search", authMW(http.HandlerFunc(webHandler.ShowSearchPage)))

	// A simple root redirect to the search page if authenticated, or login page if not.
	// This requires a slightly more complex check, so for now we'll just redirect to login.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// A simple check for the auth token cookie could be added here later.
		// For now, redirecting to login is a safe default.
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
		} else {
			// Let the mux handle 404 for other paths.
			http.NotFound(w, r)
		}
	})

	return mux
}

