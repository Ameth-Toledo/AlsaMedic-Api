package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/response"
	"AlsaMedic-Api/src/features/suppliers/domain"
)

type GetSupplierByIDUseCase struct {
	repo domain.ISuppliersRepository
}

func NewGetSupplierByIDUseCase(repo domain.ISuppliersRepository) *GetSupplierByIDUseCase {
	return &GetSupplierByIDUseCase{repo: repo}
}

func (uc *GetSupplierByIDUseCase) Execute(ctx context.Context, id string) (*response.SupplierResponse, error) {
	supplier, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(supplier)
	return &result, nil
}
