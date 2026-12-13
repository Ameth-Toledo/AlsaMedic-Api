package domain

import (
	"context"

	"AlsaMedic-Api/src/features/auth/domain/entities"
)

type IUsersRepository interface {
	Save(ctx context.Context, user *entities.User) error
	FindByEmail(ctx context.Context, email string) (*entities.User, error)
	FindByID(ctx context.Context, id string) (*entities.User, error)
	UpdatePassword(ctx context.Context, id, passwordHash string) error
}
