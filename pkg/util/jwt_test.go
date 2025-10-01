package util

import (
	"testing"
	"time"

	"log-monitoring/internal/domain"

	"github.com/google/uuid"
)

func TestGenerateAndValidateToken(t *testing.T) {
	secretKey := "test-secret-key-that-is-long-enough"
	userID := uuid.New()
	tenantID := uuid.New()
	role := domain.RoleAdmin

	t.Run("valid token", func(t *testing.T) {
		tokenString, err := GenerateToken(userID, tenantID, role, secretKey, time.Minute*5)
		if err != nil {
			t.Fatalf("GenerateToken() error = %v, wantErr %v", err, false)
		}

		claims, err := ValidateToken(tokenString, secretKey)
		if err != nil {
			t.Fatalf("ValidateToken() error = %v, wantErr %v", err, false)
		}

		if claims.UserID != userID {
			t.Errorf("claims.UserID = %v, want %v", claims.UserID, userID)
		}
		if claims.TenantID != tenantID {
			t.Errorf("claims.TenantID = %v, want %v", claims.TenantID, tenantID)
		}
		if claims.Role != role {
			t.Errorf("claims.Role = %v, want %v", claims.Role, role)
		}
	})

	t.Run("invalid secret", func(t *testing.T) {
		tokenString, err := GenerateToken(userID, tenantID, role, secretKey, time.Minute*5)
		if err != nil {
			t.Fatalf("GenerateToken() error = %v", err)
		}

		_, err = ValidateToken(tokenString, "wrong-secret")
		if err == nil {
			t.Error("ValidateToken() with wrong secret should return an error")
		}
	})

	t.Run("expired token", func(t *testing.T) {
		tokenString, err := GenerateToken(userID, tenantID, role, secretKey, -time.Minute) // Expired token
		if err != nil {
			t.Fatalf("GenerateToken() error = %v", err)
		}

		_, err = ValidateToken(tokenString, secretKey)
		if err == nil {
			t.Error("ValidateToken() with expired token should return an error")
		}
	})
}

