package usecases

import (
	"context"
	"strings"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type UpdateSaleUseCase struct {
	repo domain.ISalesRepository
}

func NewUpdateSaleUseCase(repo domain.ISalesRepository) *UpdateSaleUseCase {
	return &UpdateSaleUseCase{repo: repo}
}

// Execute valida los datos nuevos y los guarda; el repositorio revisa, con la venta bloqueada, que el
// total nuevo cubra lo ya abonado.
func (uc *UpdateSaleUseCase) Execute(ctx context.Context, identifier string, req request.UpdateSaleRequest) (*response.SaleResponse, error) {
	clientID := strings.TrimSpace(req.ClientID)
	if clientID == "" {
		return nil, ErrClientRequired
	}

	date, err := requiredDate(req.Date)
	if err != nil {
		return nil, err
	}

	concepts, err := buildConcepts(req.Concepts)
	if err != nil {
		return nil, err
	}

	sale := &entities.Sale{
		Date:      date,
		ClientID:  clientID,
		ProjectID: cleanOptional(req.ProjectID),
		Notes:     cleanOptional(req.Notes),
		Concepts:  concepts,
	}
	if err := uc.repo.Update(ctx, identifier, sale); err != nil {
		return nil, err
	}

	result := response.FromEntity(sale)

	return &result, nil
}
