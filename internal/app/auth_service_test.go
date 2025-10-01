package app

import (
	"context"
	"errors"
	"log-monitoring/internal/domain"
	"log-monitoring/pkg/util"
	"testing"
	"time"

	"github.com/google/uuid"
)

// MockUserRepository is a mock implementation of domain.UserRepository
type MockUserRepository struct {
	users map[string]*domain.User
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return user, nil
}

func (m *MockUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (m *MockUserRepository) Store(ctx context.Context, u *domain.User) error {
	return errors.New("not implemented")
}

func TestAuthService_Login(t *testing.T) {
	jwtSecret := "test-secret"
	password := "password123"
	hashedPassword, _ := util.HashPassword(password)

	user := &domain.User{
		ID:           uuid.New(),
		TenantID:     uuid.New(),
		Email:        "test@example.com",
		PasswordHash: hashedPassword,
		Role:         domain.RoleViewer,
	}

	mockRepo := &MockUserRepository{
		users: map[string]*domain.User{
			user.Email: user,
		},
	}

	authService := NewAuthService(mockRepo, jwtSecret)
	// Override expiry for predictable tests
	authService.(*authService).jwtExpiry = time.Hour

	ctx := context.Background()

	t.Run("successful login", func(t *testing.T) {
		token, err := authService.Login(ctx, user.Email, password)
		if err != nil {
			t.Fatalf("Login() error = %v, wantErr %v", err, false)
		}
		if token == "" {
			t.Error("Login() returned an empty token")
		}

		claims, err := util.ValidateToken(token, jwtSecret)
		if err != nil {
			t.Fatalf("Generated token is invalid: %v", err)
		}
		if claims.UserID != user.ID {
			t.Errorf("Token UserID = %v, want %v", claims.UserID, user.ID)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		_, err := authService.Login(ctx, "notfound@example.com", password)
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login() error = %v, want %v", err, ErrInvalidCredentials)
		}
	})

	t.Run("incorrect password", func(t *testing.T) {
		_, err := authService.Login(ctx, user.Email, "wrongpassword")
		if !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("Login() error = %v, want %v", err, ErrInvalidCredentials)
		}
	})
}

