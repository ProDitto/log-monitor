package middleware

import (
	"log-monitoring/internal/domain"
	"net/http"
)

var roleHierarchy = map[domain.UserRole]int{
	domain.RoleViewer:  1,
	domain.RoleSupport: 2,
	domain.RoleAdmin:   3,
}

// RBACMiddleware checks if the user has the required role or higher.
func RBACMiddleware(requiredRole domain.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value(UserRoleKey).(domain.UserRole)
			if !ok {
				http.Error(w, "Forbidden: Role not found in context", http.StatusForbidden)
				return
			}

			requiredLevel, ok := roleHierarchy[requiredRole]
			if !ok {
				http.Error(w, "Internal Server Error: Invalid required role configured", http.StatusInternalServerError)
				return
			}

			userLevel, ok := roleHierarchy[userRole]
			if !ok {
				http.Error(w, "Forbidden: User has an unknown role", http.StatusForbidden)
				return
			}

			if userLevel < requiredLevel {
				http.Error(w, "Forbidden: Insufficient permissions", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

