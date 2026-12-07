package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/sales/domain"
)

type DeleteSaleUseCase struct {
	repo domain.ISalesRepository
}

func NewDeleteSaleUseCase(repo domain.ISalesRepository) *DeleteSaleUseCase {
	return &DeleteSaleUseCase{repo: repo}
}

// Execute elimina la venta con sus abonos y los ingresos que generaron.
func (uc *DeleteSaleUseCase) Execute(ctx context.Context, identifier string) error {
	return uc.repo.Delete(ctx, identifier)
}
