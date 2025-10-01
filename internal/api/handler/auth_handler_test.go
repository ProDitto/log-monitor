package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log-monitoring/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

// MockAuthUseCase is a mock implementation of app.AuthUseCase
type MockAuthUseCase struct {
	LoginFunc func(ctx context.Context, email, password string) (string, error)
}

func (m *MockAuthUseCase) Login(ctx context.Context, email, password string) (string, error) {
	return m.LoginFunc(ctx, email, password)
}

func TestAuthHandler_Login(t *testing.T) {
	t.Run("successful login", func(t *testing.T) {
		mockUseCase := &MockAuthUseCase{
			LoginFunc: func(ctx context.Context, email, password string) (string, error) {
				return "test-token", nil
			},
		}
		handler := NewAuthHandler(mockUseCase)

		loginReq := LoginRequest{Email: "test@example.com", Password: "password"}
		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(body))
		rr := httptest.NewRecorder()

		handler.Login(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusOK)
		}

		var resp LoginResponse
		if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
			t.Fatalf("could not decode response: %v", err)
		}
		if resp.Token != "test-token" {
			t.Errorf("handler returned unexpected token: got %v want %v", resp.Token, "test-token")
		}
	})

	t.Run("invalid credentials", func(t *testing.T) {
		mockUseCase := &MockAuthUseCase{
			LoginFunc: func(ctx context.Context, email, password string) (string, error) {
				return "", app.ErrInvalidCredentials
			},
		}
		handler := NewAuthHandler(mockUseCase)

		loginReq := LoginRequest{Email: "test@example.com", Password: "wrong"}
		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(body))
		rr := httptest.NewRecorder()

		handler.Login(rr, req)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusUnauthorized)
		}
	})

	t.Run("bad request body", func(t *testing.T) {
		handler := NewAuthHandler(&MockAuthUseCase{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader([]byte("{invalid json")))
		rr := httptest.NewRecorder()

		handler.Login(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusBadRequest)
		}
	})

	t.Run("internal server error", func(t *testing.T) {
		mockUseCase := &MockAuthUseCase{
			LoginFunc: func(ctx context.Context, email, password string) (string, error) {
				return "", errors.New("some internal error")
			},
		}
		handler := NewAuthHandler(mockUseCase)

		loginReq := LoginRequest{Email: "test@example.com", Password: "password"}
		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(body))
		rr := httptest.NewRecorder()

		handler.Login(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf("handler returned wrong status code: got %v want %v", rr.Code, http.StatusInternalServerError)
		}
	})
}

