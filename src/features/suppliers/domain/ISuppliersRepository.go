package domain

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/domain/entities"
)

type ISuppliersRepository interface {
	Save(ctx context.Context, supplier *entities.Supplier) error
	Update(ctx context.Context, supplier *entities.Supplier) error
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.Supplier, error)
	FindAll(ctx context.Context) ([]entities.Supplier, error)
}
