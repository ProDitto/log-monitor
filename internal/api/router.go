package api

import (
	"net/http"

	"log-monitoring/internal/api/handler"
)

func NewRouter(authHandler *handler.AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Public routes
	mux.HandleFunc("GET /login", authHandler.ShowLoginPage)
	mux.HandleFunc("POST /api/v1/login", authHandler.Login)

	// Placeholder for a protected route to demonstrate middleware
	// protectedMux := http.NewServeMux()
	// protectedMux.HandleFunc("/api/v1/protected", func(w http.ResponseWriter, r *http.Request) {
	// 	w.Write([]byte("This is a protected area"))
	// })
	// mux.Handle("/api/v1/protected", middleware.AuthMiddleware(jwtSecret)(protectedMux))

	return mux
}

