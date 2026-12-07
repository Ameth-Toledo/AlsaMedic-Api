package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
)

type GetProductByIDUseCase struct {
	repo domain.IInventoryRepository
}

func NewGetProductByIDUseCase(repo domain.IInventoryRepository) *GetProductByIDUseCase {
	return &GetProductByIDUseCase{repo: repo}
}

func (uc *GetProductByIDUseCase) Execute(ctx context.Context, id string) (*response.ProductResponse, error) {
	product, err := uc.repo.FindProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.ProductFromEntity(product)
	return &result, nil
}
