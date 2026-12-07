package domain

import (
	"context"

	"AlsaMedic-Api/src/features/inventory/domain/entities"
)

type IInventoryRepository interface {
	// SaveProduct crea el producto y, si viene, su movimiento inicial en la misma transacción.
	SaveProduct(ctx context.Context, product *entities.Product, initial *entities.Movement) error
	// UpdateProduct guarda el producto. Con la fila bloqueada llama a adjustment con la
	// existencia anterior; si devuelve un movimiento, lo registra en la misma transacción.
	UpdateProduct(ctx context.Context, product *entities.Product, adjustment func(previousStock float64) *entities.Movement) error
	DeleteProduct(ctx context.Context, id string) error
	FindProductByID(ctx context.Context, id string) (*entities.Product, error)
	FindAllProducts(ctx context.Context) ([]entities.Product, error)
	// RegisterMovement aplica el movimiento a la existencia y lo guarda en una transacción.
	// Una salida mayor a la existencia devuelve ErrInsufficientStock.
	RegisterMovement(ctx context.Context, movement *entities.Movement) error
	// FindMovements lista los movimientos, de un producto si productID no es nil.
	FindMovements(ctx context.Context, productID *string) ([]entities.Movement, error)
}
