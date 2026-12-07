package usecases

import (
	"context"
	"strings"

	"AlsaMedic-Api/src/features/sales/application/dtos/request"
	"AlsaMedic-Api/src/features/sales/application/dtos/response"
	"AlsaMedic-Api/src/features/sales/domain"
	"AlsaMedic-Api/src/features/sales/domain/entities"
)

type CreateSaleUseCase struct {
	repo domain.ISalesRepository
}

func NewCreateSaleUseCase(repo domain.ISalesRepository) *CreateSaleUseCase {
	return &CreateSaleUseCase{repo: repo}
}

func (uc *CreateSaleUseCase) Execute(ctx context.Context, req request.CreateSaleRequest) (*response.SaleResponse, error) {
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

	if err := uc.repo.Save(ctx, sale); err != nil {
		return nil, err
	}

	result := response.FromEntity(sale)
	return &result, nil
}
