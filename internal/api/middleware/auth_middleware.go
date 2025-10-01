package middleware

import (
	"context"
	"net/http"
	"strings"

	"log-monitoring/pkg/util"

	"github.com/google/uuid"
)

type contextKey string

const (
	TenantIDKey contextKey = "tenantID"
	UserIDKey   contextKey = "userID"
)

// AuthMiddleware creates a middleware to handle JWT authentication.
// It checks for a token in the "Authorization" header or "auth_token" query parameter.
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Check Authorization header
			authHeader := r.Header.Get("Authorization")
			tokenString := ""
			if strings.HasPrefix(authHeader, "Bearer ") {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}

			// 2. If not in header, check query parameter (for SSE/EventSource)
			if tokenString == "" {
				tokenString = r.URL.Query().Get("auth_token")
			}

			if tokenString == "" {
				http.Error(w, "Unauthorized: Missing token", http.StatusUnauthorized)
				return
			}

			claims, err := util.ValidateToken(tokenString, jwtSecret)
			if err != nil {
				http.Error(w, "Unauthorized: Invalid token", http.StatusUnauthorized)
				return
			}

			// Store tenant and user IDs in context
			ctx := context.WithValue(r.Context(), TenantIDKey, claims.TenantID)
			ctx = context.WithValue(ctx, UserIDKey, claims.UserID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

