package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
)

type ListMovementsUseCase struct {
	repo domain.IInventoryRepository
}

func NewListMovementsUseCase(repo domain.IInventoryRepository) *ListMovementsUseCase {
	return &ListMovementsUseCase{repo: repo}
}

// Execute lista los movimientos, de un producto si productID no es nil.
func (uc *ListMovementsUseCase) Execute(ctx context.Context, productID *string) ([]response.MovementResponse, error) {
	movements, err := uc.repo.FindMovements(ctx, productID)
	if err != nil {
		return nil, err
	}

	return response.MovementsFromEntities(movements), nil
}
