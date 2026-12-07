package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/domain"
)

type DeleteProductUseCase struct {
	repo domain.IInventoryRepository
}

func NewDeleteProductUseCase(repo domain.IInventoryRepository) *DeleteProductUseCase {
	return &DeleteProductUseCase{repo: repo}
}

// Execute elimina el producto junto con sus movimientos.
func (uc *DeleteProductUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.DeleteProduct(ctx, id)
}
