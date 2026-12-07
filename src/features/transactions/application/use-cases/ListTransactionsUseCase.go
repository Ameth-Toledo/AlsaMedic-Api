package usecases

import (
	"context"
	"strings"
	"time"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/dtos/response"
	"AlsaMedic-Api/src/features/transactions/domain"
	"AlsaMedic-Api/src/features/transactions/domain/entities"
)

type ListTransactionsUseCase struct {
	repo domain.ITransactionsRepository
}

func NewListTransactionsUseCase(repo domain.ITransactionsRepository) *ListTransactionsUseCase {
	return &ListTransactionsUseCase{repo: repo}
}

// Execute lista del más reciente al más antiguo; con la misma fecha, el número mayor primero.
func (uc *ListTransactionsUseCase) Execute(ctx context.Context, query request.ListTransactionsQuery) ([]response.TransactionResponse, error) {
	filters := entities.Filters{Category: strings.TrimSpace(query.Category)}

	if query.Type != "" {
		if query.Type != entities.TypeIncome && query.Type != entities.TypeExpense {
			return nil, ErrInvalidType
		}
		filters.Type = query.Type
	}

	if query.ProjectID != "" {
		projectID := query.ProjectID
		filters.ProjectID = &projectID
	}

	var err error
	if filters.DateFrom, err = optionalDate(query.DateFrom); err != nil {
		return nil, err
	}
	if filters.DateTo, err = optionalDate(query.DateTo); err != nil {
		return nil, err
	}

	transactions, err := uc.repo.FindAll(ctx, filters)
	if err != nil {
		return nil, err
	}

	return response.FromEntities(transactions), nil
}

func optionalDate(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return nil, ErrInvalidDate
	}

	return &parsed, nil
}
