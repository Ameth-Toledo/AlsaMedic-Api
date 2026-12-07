package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/dtos/response"
	"AlsaMedic-Api/src/features/quotations/domain"
)

type CreateQuotationUseCase struct {
	repo domain.IQuotationsRepository
}

func NewCreateQuotationUseCase(repo domain.IQuotationsRepository) *CreateQuotationUseCase {
	return &CreateQuotationUseCase{repo: repo}
}

func (uc *CreateQuotationUseCase) Execute(ctx context.Context, req request.CreateQuotationRequest) (*response.QuotationResponse, error) {
	quotation, err := buildQuotation(quotationFields(req))
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, quotation); err != nil {
		return nil, err
	}

	result := response.FromEntity(quotation)
	return &result, nil
}
