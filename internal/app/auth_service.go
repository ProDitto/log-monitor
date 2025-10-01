package app

import (
	"context"
	"errors"
	"time"

	"log-monitoring/internal/domain"
	"log-monitoring/pkg/util"
)

type authService struct {
	userRepo  domain.UserRepository
	jwtSecret string
	jwtExpiry time.Duration
}

func NewAuthService(userRepo domain.UserRepository, jwtSecret string) AuthUseCase {
	return &authService{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtExpiry: time.Hour * 24, // 24-hour token expiry
	}
}

func (s *authService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !util.CheckPasswordHash(password, user.PasswordHash) {
		return "", errors.New("invalid credentials")
	}

	token, err := util.GenerateToken(user.ID, user.TenantID, s.jwtSecret, s.jwtExpiry)
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return token, nil
}

