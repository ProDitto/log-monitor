package app

import (
	"context"
)

type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, error)
}

