package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
)

type GetSaleByIDUseCase struct {
	repo domain.ISalesRepository
}

func NewGetSaleByIDUseCase(repo domain.ISalesRepository) *GetSaleByIDUseCase {
	return &GetSaleByIDUseCase{repo: repo}
}

// Execute busca por id UUID o por folio.
func (uc *GetSaleByIDUseCase) Execute(ctx context.Context, identifier string) (*response.SaleResponse, error) {
	sale, err := uc.repo.FindByID(ctx, identifier)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(sale)
	return &result, nil
}
