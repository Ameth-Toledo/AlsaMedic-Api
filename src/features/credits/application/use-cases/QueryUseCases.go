package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/credits/application/dtos/response"
	"AlsaMedic-Api/src/features/credits/domain"
)

type GetCreditByIDUseCase struct{ repo domain.ICreditsRepository }

func NewGetCreditByIDUseCase(repo domain.ICreditsRepository) *GetCreditByIDUseCase {
	return &GetCreditByIDUseCase{repo: repo}
}

func (uc *GetCreditByIDUseCase) Execute(ctx context.Context, identifier string) (*response.CreditResponse, error) {
	credit, err := uc.repo.FindByID(ctx, identifier)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(credit)
	return &result, nil
}

type ListCreditsUseCase struct{ repo domain.ICreditsRepository }

func NewListCreditsUseCase(repo domain.ICreditsRepository) *ListCreditsUseCase {
	return &ListCreditsUseCase{repo: repo}
}

// Execute devuelve los créditos del más reciente al más antiguo, con su resumen.
func (uc *ListCreditsUseCase) Execute(ctx context.Context) (*response.OverviewResponse, error) {
	credits, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := response.OverviewFromEntities(credits)
	return &result, nil
}

type DeleteCreditUseCase struct{ repo domain.ICreditsRepository }

func NewDeleteCreditUseCase(repo domain.ICreditsRepository) *DeleteCreditUseCase {
	return &DeleteCreditUseCase{repo: repo}
}

// Execute elimina el crédito con sus pagos y los movimientos que generó en el libro.
func (uc *DeleteCreditUseCase) Execute(ctx context.Context, identifier string) error {
	return uc.repo.Delete(ctx, identifier)
}
