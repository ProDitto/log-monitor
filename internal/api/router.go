package api

import (
	"log-monitoring/internal/api/handler"
	"log-monitoring/internal/api/middleware"
	"log-monitoring/internal/domain"
	"log-monitoring/pkg/observability"
	"net/http"

	"github.com/redis/go-redis/v9"
)

func NewRouter(
	authHandler *handler.AuthHandler,
	webHandler *handler.WebHandler,
	ingestHandler *handler.IngestHandler,
	searchHandler *handler.SearchHandler,
	tailHandler *handler.TailHandler,
	jwtSecret string,
	redisClient *redis.Client,
	metrics *observability.Metrics,
) *http.ServeMux {
	mux := http.NewServeMux()

	// Middlewares
	authMW := middleware.AuthMiddleware(jwtSecret)
	instrumentMW := middleware.InstrumentMiddleware(metrics)
	rateLimitMW := middleware.RateLimitMiddleware(redisClient, 100, 200) // 100 RPS, burst 200
	adminOnlyMW := middleware.RBACMiddleware(domain.RoleAdmin)
	viewerOrHigherMW := middleware.RBACMiddleware(domain.RoleViewer)

	// Static files
	fileServer := http.FileServer(http.Dir("./web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fileServer))

	// Public routes
	mux.Handle("GET /login", instrumentMW(http.HandlerFunc(authHandler.ShowLoginPage)))
	mux.Handle("POST /api/v1/login", instrumentMW(http.HandlerFunc(authHandler.Login)))

	// Protected web routes
	mux.Handle("GET /search", instrumentMW(authMW(viewerOrHigherMW(http.HandlerFunc(webHandler.ShowSearchPage)))))

	// Protected API routes
	mux.Handle("POST /api/v1/ingest/bulk", instrumentMW(authMW(rateLimitMW(http.HandlerFunc(ingestHandler.Ingest)))))
	mux.Handle("GET /api/v1/search", instrumentMW(authMW(viewerOrHigherMW(http.HandlerFunc(searchHandler.Search)))))
	mux.Handle("GET /api/v1/tail", instrumentMW(authMW(viewerOrHigherMW(http.HandlerFunc(tailHandler.Tail)))))

	// Example of an admin-only route (handlers not implemented in this step)
	// mux.Handle("POST /api/v1/admin/alerts", instrumentMW(authMW(adminOnlyMW(http.HandlerFunc(alertHandler.Create)))))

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

