package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/dtos/response"
	"AlsaMedic-Api/src/features/transactions/domain"
)

type CreateTransactionUseCase struct {
	repo domain.ITransactionsRepository
}

func NewCreateTransactionUseCase(repo domain.ITransactionsRepository) *CreateTransactionUseCase {
	return &CreateTransactionUseCase{repo: repo}
}

func (uc *CreateTransactionUseCase) Execute(ctx context.Context, req request.CreateTransactionRequest) (*response.TransactionResponse, error) {
	transaction, err := buildTransaction(ctx, uc.repo, transactionFields(req))
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, transaction); err != nil {
		return nil, err
	}

	result := response.FromEntity(transaction)
	return &result, nil
}
