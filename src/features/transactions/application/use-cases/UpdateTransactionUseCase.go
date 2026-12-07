package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/application/dtos/request"
	"AlsaMedic-Api/src/features/transactions/application/dtos/response"
	"AlsaMedic-Api/src/features/transactions/domain"
)

type UpdateTransactionUseCase struct {
	repo domain.ITransactionsRepository
}

func NewUpdateTransactionUseCase(repo domain.ITransactionsRepository) *UpdateTransactionUseCase {
	return &UpdateTransactionUseCase{repo: repo}
}

// Execute edita un movimiento manual. Los automáticos (cobros de venta, pagos a
// proveedor, créditos) los gobierna el módulo que los creó y no se editan aquí.
func (uc *UpdateTransactionUseCase) Execute(ctx context.Context, id string, req request.UpdateTransactionRequest) (*response.TransactionResponse, error) {
	current, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current.Automatic {
		return nil, domain.ErrAutomaticLocked
	}

	transaction, err := buildTransaction(ctx, uc.repo, transactionFields(req))
	if err != nil {
		return nil, err
	}
	transaction.ID = id

	if err := uc.repo.Update(ctx, transaction); err != nil {
		return nil, err
	}

	result := response.FromEntity(transaction)
	return &result, nil
}
