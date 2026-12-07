package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/application/dtos/response"
	"AlsaMedic-Api/src/features/inventory/domain"
)

type ListProductsUseCase struct {
	repo domain.IInventoryRepository
}

func NewListProductsUseCase(repo domain.IInventoryRepository) *ListProductsUseCase {
	return &ListProductsUseCase{repo: repo}
}

func (uc *ListProductsUseCase) Execute(ctx context.Context) ([]response.ProductResponse, error) {
	products, err := uc.repo.FindAllProducts(ctx)
	if err != nil {
		return nil, err
	}

	return response.ProductsFromEntities(products), nil
}
