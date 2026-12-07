package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/application/dtos/response"
	"AlsaMedic-Api/src/features/quotations/domain"
)

type GetQuotationByIDUseCase struct {
	repo domain.IQuotationsRepository
}

func NewGetQuotationByIDUseCase(repo domain.IQuotationsRepository) *GetQuotationByIDUseCase {
	return &GetQuotationByIDUseCase{repo: repo}
}

func (uc *GetQuotationByIDUseCase) Execute(ctx context.Context, id string) (*response.QuotationResponse, error) {
	quotation, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(quotation)
	return &result, nil
}
