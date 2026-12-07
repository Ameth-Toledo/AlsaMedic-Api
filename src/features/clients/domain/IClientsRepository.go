package domain

import (
	"context"

	"AlsaMedic-Api/src/features/clients/domain/entities"
)

type IClientsRepository interface {
	Save(ctx context.Context, client *entities.Client) error
	Update(ctx context.Context, client *entities.Client) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.Client, error)
	FindAll(ctx context.Context) ([]entities.Client, error)
}
