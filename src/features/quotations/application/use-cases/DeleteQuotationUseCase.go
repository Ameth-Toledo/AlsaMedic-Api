package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/domain"
)

type DeleteQuotationUseCase struct {
	repo domain.IQuotationsRepository
}

func NewDeleteQuotationUseCase(repo domain.IQuotationsRepository) *DeleteQuotationUseCase {
	return &DeleteQuotationUseCase{repo: repo}
}

func (uc *DeleteQuotationUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
