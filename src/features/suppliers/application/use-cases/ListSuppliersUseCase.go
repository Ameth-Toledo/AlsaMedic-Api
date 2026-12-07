package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/application/dtos/response"
	"AlsaMedic-Api/src/features/suppliers/domain"
)

type ListSuppliersUseCase struct {
	repo domain.ISuppliersRepository
}

func NewListSuppliersUseCase(repo domain.ISuppliersRepository) *ListSuppliersUseCase {
	return &ListSuppliersUseCase{repo: repo}
}

func (uc *ListSuppliersUseCase) Execute(ctx context.Context) ([]response.SupplierResponse, error) {
	suppliers, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(suppliers), nil
}
