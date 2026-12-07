package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/application/dtos/response"
	"AlsaMedic-Api/src/features/quotations/domain"
)

type ListQuotationsUseCase struct {
	repo domain.IQuotationsRepository
}

func NewListQuotationsUseCase(repo domain.IQuotationsRepository) *ListQuotationsUseCase {
	return &ListQuotationsUseCase{repo: repo}
}

func (uc *ListQuotationsUseCase) Execute(ctx context.Context) ([]response.QuotationResponse, error) {
	quotations, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(quotations), nil
}
