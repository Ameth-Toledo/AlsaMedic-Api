package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/quotations/application/dtos/request"
	"AlsaMedic-Api/src/features/quotations/application/dtos/response"
	"AlsaMedic-Api/src/features/quotations/domain"
	"AlsaMedic-Api/src/features/quotations/domain/entities"
)

type ChangeQuotationStatusUseCase struct {
	repo domain.IQuotationsRepository
}

func NewChangeQuotationStatusUseCase(repo domain.IQuotationsRepository) *ChangeQuotationStatusUseCase {
	return &ChangeQuotationStatusUseCase{repo: repo}
}

// Execute cambia el estado. "Convertida en venta" solo lo marca Ventas al convertir, y una
// cotización ya convertida no vuelve a otro estado.
func (uc *ChangeQuotationStatusUseCase) Execute(ctx context.Context, id string, req request.ChangeQuotationStatusRequest) (*response.QuotationResponse, error) {
	if req.Status == entities.StatusConverted {
		return nil, ErrConvertFromSales
	}
	if !manualStatuses[req.Status] {
		return nil, ErrInvalidStatus
	}

	current, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Status == entities.StatusConverted {
		return nil, domain.ErrQuotationConverted
	}

	if err := uc.repo.UpdateStatus(ctx, id, req.Status); err != nil {
		return nil, err
	}

	current.Status = req.Status
	result := response.FromEntity(current)
	return &result, nil
}
