package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/application/dtos/response"
	"AlsaMedic-Api/src/features/transactions/domain"
)

type ListCategoriesUseCase struct {
	repo domain.ITransactionsRepository
}

func NewListCategoriesUseCase(repo domain.ITransactionsRepository) *ListCategoriesUseCase {
	return &ListCategoriesUseCase{repo: repo}
}

// Execute lista las categorías de ingresos y egresos; las del sistema vienen marcadas.
func (uc *ListCategoriesUseCase) Execute(ctx context.Context) ([]response.CategoryResponse, error) {
	categories, err := uc.repo.FindCategories(ctx)
	if err != nil {
		return nil, err
	}

	return response.CategoriesFromEntities(categories), nil
}
