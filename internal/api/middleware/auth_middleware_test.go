package middleware

import (
	"log-monitoring/internal/domain"
	"log-monitoring/pkg/util"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAuthMiddleware(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	tenantID := uuid.New()
	role := domain.RoleViewer

	// A simple handler that checks if the context values are set
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxUserID := r.Context().Value(UserIDKey)
		if ctxUserID == nil || ctxUserID.(uuid.UUID) != userID {
			t.Errorf("UserID not set correctly in context")
		}

		ctxTenantID := r.Context().Value(TenantIDKey)
		if ctxTenantID == nil || ctxTenantID.(uuid.UUID) != tenantID {
			t.Errorf("TenantID not set correctly in context")
		}

		ctxUserRole := r.Context().Value(UserRoleKey)
		if ctxUserRole == nil || ctxUserRole.(domain.UserRole) != role {
			t.Errorf("UserRole not set correctly in context")
		}

		w.WriteHeader(http.StatusOK)
	})

	middleware := AuthMiddleware(secret)
	handlerToTest := middleware(testHandler)

	t.Run("valid token in header", func(t *testing.T) {
		token, _ := util.GenerateToken(userID, tenantID, role, secret, time.Minute)
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("valid token in query param", func(t *testing.T) {
		token, _ := util.GenerateToken(userID, tenantID, role, secret, time.Minute)
		req := httptest.NewRequest("GET", "/?auth_token="+token, nil)
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
		}
	})

	t.Run("no token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})

	t.Run("invalid token format", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})

	t.Run("token with wrong secret", func(t *testing.T) {
		token, _ := util.GenerateToken(userID, tenantID, role, "wrong-secret", time.Minute)
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})

	t.Run("expired token", func(t *testing.T) {
		token, _ := util.GenerateToken(userID, tenantID, role, secret, -time.Minute)
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rr := httptest.NewRecorder()

		handlerToTest.ServeHTTP(rr, req)

		if status := rr.Code; status != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusUnauthorized)
		}
	})
}

