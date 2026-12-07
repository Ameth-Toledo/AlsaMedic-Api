package domain

import (
	"context"

	"AlsaMedic-Api/src/features/transactions/domain/entities"
)

type ITransactionsRepository interface {
	// Save crea un movimiento manual y le asigna número y folio consecutivos.
	Save(ctx context.Context, transaction *entities.Transaction) error
	// Update modifica un movimiento manual; los automáticos no se tocan.
	Update(ctx context.Context, transaction *entities.Transaction) error
	// Delete elimina un movimiento manual; los automáticos no se tocan.
	Delete(ctx context.Context, id string) error
	FindByID(ctx context.Context, id string) (*entities.Transaction, error)
	FindAll(ctx context.Context, filters entities.Filters) ([]entities.Transaction, error)
	// FindCategory busca una categoría por tipo y nombre; ErrCategoryNotFound si no existe.
	FindCategory(ctx context.Context, transactionType string, name string) (*entities.Category, error)
	FindCategories(ctx context.Context) ([]entities.Category, error)
}
