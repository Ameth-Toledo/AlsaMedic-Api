package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/suppliers/domain"
)

type DeleteSupplierUseCase struct {
	repo domain.ISuppliersRepository
}

func NewDeleteSupplierUseCase(repo domain.ISuppliersRepository) *DeleteSupplierUseCase {
	return &DeleteSupplierUseCase{repo: repo}
}

func (uc *DeleteSupplierUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
