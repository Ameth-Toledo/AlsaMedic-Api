package domain

import (
	"context"

	"AlsaMedic-Api/src/features/peoples/domain/entities"
)

type IPeoplesRepository interface {
	Save(ctx context.Context, people *entities.People) error
	Update(ctx context.Context, people *entities.People) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.People, error)
	FindAll(ctx context.Context) ([]entities.People, error)
}
