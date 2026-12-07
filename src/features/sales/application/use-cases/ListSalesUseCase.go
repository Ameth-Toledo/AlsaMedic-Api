package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
)

type ListSalesUseCase struct {
	repo domain.ISalesRepository
}

func NewListSalesUseCase(repo domain.ISalesRepository) *ListSalesUseCase {
	return &ListSalesUseCase{repo: repo}
}

func (uc *ListSalesUseCase) Execute(ctx context.Context) ([]response.SaleResponse, error) {
	sales, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(sales), nil
}
