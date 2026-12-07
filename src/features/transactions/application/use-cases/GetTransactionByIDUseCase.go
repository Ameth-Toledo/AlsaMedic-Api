package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/application/dtos/response"
	"AlsaMedic-Api/src/features/transactions/domain"
)

type GetTransactionByIDUseCase struct {
	repo domain.ITransactionsRepository
}

func NewGetTransactionByIDUseCase(repo domain.ITransactionsRepository) *GetTransactionByIDUseCase {
	return &GetTransactionByIDUseCase{repo: repo}
}

func (uc *GetTransactionByIDUseCase) Execute(ctx context.Context, id string) (*response.TransactionResponse, error) {
	transaction, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	result := response.FromEntity(transaction)
	return &result, nil
}
