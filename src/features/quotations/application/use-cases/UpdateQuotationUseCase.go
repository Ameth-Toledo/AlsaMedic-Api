package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/dtos/response"
	"AlsaMedic-Api/src/features/quotations/domain"
	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

type UpdateQuotationUseCase struct {
	repo domain.IQuotationsRepository
}

func NewUpdateQuotationUseCase(repo domain.IQuotationsRepository) *UpdateQuotationUseCase {
	return &UpdateQuotationUseCase{repo: repo}
}

// Execute actualiza la cotización. Una ya convertida en venta conserva ese estado: se
// puede corregir, pero no cambiarle el estado.
func (uc *UpdateQuotationUseCase) Execute(ctx context.Context, id string, req request.UpdateQuotationRequest) (*response.QuotationResponse, error) {
	current, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	fields := quotationFields(req)
	if current.Status == entities.StatusConverted {
		if fields.Status != "" && fields.Status != entities.StatusConverted {
			return nil, domain.ErrQuotationConverted
		}
		fields.Status = entities.StatusDraft // se valida como cualquier otro y se restaura abajo
	}

	quotation, err := buildQuotation(fields)
	if err != nil {
		return nil, err
	}
	quotation.ID = id
	if current.Status == entities.StatusConverted {
		quotation.Status = entities.StatusConverted
	}

	if err := uc.repo.Update(ctx, quotation); err != nil {
		return nil, err
	}

	result := response.FromEntity(quotation)
	return &result, nil
}
