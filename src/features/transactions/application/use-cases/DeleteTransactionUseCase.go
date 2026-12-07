package usecases

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/domain"
)

type DeleteTransactionUseCase struct {
	repo domain.ITransactionsRepository
}

func NewDeleteTransactionUseCase(repo domain.ITransactionsRepository) *DeleteTransactionUseCase {
	return &DeleteTransactionUseCase{repo: repo}
}

// Execute elimina un movimiento manual; los automáticos los retira el módulo que los creó.
func (uc *DeleteTransactionUseCase) Execute(ctx context.Context, id string) error {
	current, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if current.Automatic {
		return domain.ErrAutomaticLocked
	}

	return uc.repo.Delete(ctx, id)
}
